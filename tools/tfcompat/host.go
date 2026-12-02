// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Includes modified code from grpc-proxy, Copyright 2017 Michal Witkowski, Apache-2.0.

package tfcompat

// A provider binary is started as an ordinary go-plugin client and re-served
// to terraform on a unix socket through TF_REATTACH_PROVIDERS. The re-serving
// is a byte-level gRPC pass-through with one exception: ConfigureProvider is
// answered here, with success, and never reaches the provider. That is what
// keeps the run offline (a provider may dial its API in Configure — this
// one does, to check its organization) and it is why no
// terraform init, dev_overrides or plugin cache is involved. A Host is never
// shared by terraform runs that overlap in time, so "the provider died during
// this run" is exact.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"syscall"

	"github.com/hashicorp/go-hclog"
	"github.com/hashicorp/go-plugin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// Provider is a built provider binary plus the arguments and environment to
// start it with. Stderr, when set, receives what the provider process itself
// writes there — where a Go panic prints; one writer given to both OLD and
// NEW is written from two goroutines at once.
type Provider struct {
	Path   string
	Args   []string
	Env    []string
	Dir    string // the directory the provider process runs in; "" is this process's
	Stderr io.Writer
}

// tuned is the environment every hosted provider starts with, ahead of the
// caller's own Provider.Env. The plugin SDK's loggers default to TRACE for
// every subsystem and nothing here reads them: about a fifth of a framework
// provider's CPU. And a framework provider allocates heavily per request, so
// letting its heap grow before collecting (GOGC=400: roughly 110 MB resident
// instead of 70 on the largest provider tried) saves about a quarter more.
var tuned = []string{"TF_LOG_SDK=off", "TF_LOG_SDK_PROTO=off", "TF_LOG_SDK_FRAMEWORK=off", "GOGC=400"}

// Host is a running, resident provider reachable by terraform. If the
// provider process dies (a panic in a plan handler, say) the death is noted
// and the process restarted for the next request.
type Host struct {
	Reattach string // value for TF_REATTACH_PROVIDERS
	provider Provider
	server   *grpc.Server
	sock     string
	mu       sync.Mutex
	client   *plugin.Client
	upstream *grpc.ClientConn
	died     bool  // the relay saw the provider go away under a request since Died was last read
	relaunch bool  // the provider was found dead and restarted since Died was last read
	err      error // the provider could not be restarted
}

var hosts sync.Map // every live Host, so an interrupted run can still kill its providers

// frame carries one gRPC message without decoding it.
type frame struct{ b []byte }
type rawCodec struct{}

func (rawCodec) Marshal(v any) ([]byte, error) { return v.(*frame).b, nil }
func (rawCodec) Unmarshal(d []byte, v any) error {
	v.(*frame).b = append([]byte(nil), d...)
	return nil
}
func (rawCodec) Name() string { return "proto" }

// connPlugin hands back go-plugin's own client connection undecorated.
type connPlugin struct{ plugin.NetRPCUnsupportedPlugin }

func (connPlugin) GRPCServer(*plugin.GRPCBroker, *grpc.Server) error { return nil }
func (connPlugin) GRPCClient(_ context.Context, _ *plugin.GRPCBroker, c *grpc.ClientConn) (any, error) {
	return c, nil
}

// StartHost launches p and serves it at registry address addr on unix socket sock.
func StartHost(p Provider, addr, sock string) (*Host, error) {
	h := &Host{provider: p, sock: sock}
	version, err := h.launch()
	if err != nil {
		return nil, err
	}
	if version != 6 {
		h.client.Kill()
		return nil, fmt.Errorf("%s speaks plugin protocol %d; only protocol 6 providers are supported", p.Path, version)
	}
	if len(sock) > 100 { // sun_path is 108 bytes; terraform must be able to dial it
		h.client.Kill()
		return nil, fmt.Errorf("work directory path too long for a unix socket: %s", sock)
	}
	_ = os.Remove(sock) // a socket an earlier run left behind
	lis, err := net.Listen("unix", sock)
	if err != nil {
		h.client.Kill()
		return nil, err
	}
	h.server = grpc.NewServer(grpc.MaxRecvMsgSize(math.MaxInt32), grpc.UnknownServiceHandler(func(_ any, ss grpc.ServerStream) error {
		method, _ := grpc.MethodFromServerStream(ss)
		if method == "/tfplugin6.Provider/ConfigureProvider" {
			if err := ss.RecvMsg(&frame{}); err != nil {
				return err
			}
			return ss.SendMsg(&frame{}) // the empty response: configured, no diagnostics
		}
		upstream, err := h.conn()
		if err != nil {
			return status.Error(codes.Unavailable, err.Error())
		}
		return h.relay(ss, upstream, method)
	}), grpc.ForceServerCodec(rawCodec{}))
	go func() { _ = h.server.Serve(lis) }() // returns once Close stops the server
	reattach, _ := json.Marshal(map[string]any{addr: map[string]any{
		"Protocol": "grpc", "ProtocolVersion": version, "Pid": os.Getpid(), "Test": true,
		"Addr": map[string]string{"Network": "unix", "String": sock},
	}})
	h.Reattach = string(reattach)
	hosts.Store(h, true)
	return h, nil
}

func (h *Host) launch() (int, error) {
	cmd := exec.Command(h.provider.Path, h.provider.Args...)
	cmd.Dir = h.provider.Dir
	cmd.Env = append(append(append(os.Environ(), tuned...), "TMPDIR="+filepath.Dir(h.sock)), h.provider.Env...) // later wins: SkipHostEnv stops go-plugin appending the environment again; TMPDIR keeps a dying plugin's stray socket inside the work directory
	reaped(cmd)
	h.client = plugin.NewClient(&plugin.ClientConfig{
		HandshakeConfig: plugin.HandshakeConfig{
			MagicCookieKey:   "TF_PLUGIN_MAGIC_COOKIE",
			MagicCookieValue: "d602bf8f470bc67ca7faa0386276bbdd4330efaf76d1a219cb4d6991ca9872b2",
		},
		Cmd:              cmd,
		SkipHostEnv:      true,
		Stderr:           h.provider.Stderr,
		AllowedProtocols: []plugin.Protocol{plugin.ProtocolGRPC},
		VersionedPlugins: map[int]plugin.PluginSet{5: {"provider": connPlugin{}}, 6: {"provider": connPlugin{}}},
		Logger:           hclog.New(&hclog.LoggerOptions{Level: hclog.Off, Output: io.Discard}),
		AutoMTLS:         true,
	})
	rpc, err := h.client.Client()
	if err != nil {
		h.client.Kill()
		return 0, fmt.Errorf("start %s: %w", h.provider.Path, err)
	}
	raw, err := rpc.Dispense("provider")
	if err != nil {
		h.client.Kill()
		return 0, fmt.Errorf("start %s: %w", h.provider.Path, err)
	}
	h.upstream = raw.(*grpc.ClientConn)
	return h.client.NegotiatedVersion(), nil
}

// conn returns a connection to a live provider process, restarting it if it died.
func (h *Host) conn() (*grpc.ClientConn, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if (h.client.Exited() || !h.alive()) && h.err == nil {
		h.relaunch = true
		h.client.Kill()
		if _, err := h.launch(); err != nil {
			h.err = err
		}
	}
	return h.upstream, h.err
}

// exited reports, once, whether the provider went away under a request since
// the last call, and any failure to bring it back. A transport failure seen
// by the relay counts only if the process really is gone: under load a live
// child can be momentarily unreachable, and that is not a verdict.
func (h *Host) exited() (bool, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	died := h.relaunch || h.client.Exited() || h.died && !h.alive()
	h.died, h.relaunch = false, false
	return died, h.err
}

// alive asks the kernel whether the provider process still runs: it exists
// and, where /proc can say, is not merely waiting to be reaped.
func (h *Host) alive() bool {
	rc := h.client.ReattachConfig()
	if rc == nil || rc.Pid <= 0 || syscall.Kill(rc.Pid, 0) != nil {
		return false
	}
	stat, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", rc.Pid))
	if i := bytes.LastIndexByte(stat, ')'); err == nil && i >= 0 && i+2 < len(stat) {
		return stat[i+2] != 'Z' && stat[i+2] != 'X'
	}
	return true
}

func (h *Host) relay(ss grpc.ServerStream, upstream *grpc.ClientConn, method string) error {
	ctx, cancel := context.WithCancel(ss.Context())
	defer cancel()
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		ctx = metadata.NewOutgoingContext(ctx, md.Copy())
	}
	gone := func(err error) error { // a transport failure, not an answer: the child is gone
		if s, ok := status.FromError(err); ok && s.Code() != codes.Unavailable {
			return s.Err()
		}
		h.mu.Lock()
		h.died = true
		h.mu.Unlock()
		return status.Error(codes.Unavailable, err.Error())
	}
	cs, err := upstream.NewStream(ctx, &grpc.StreamDesc{ServerStreams: true, ClientStreams: true}, method, grpc.ForceCodec(rawCodec{}))
	if err != nil {
		return gone(err)
	}
	go func() {
		for {
			var f frame
			if err := ss.RecvMsg(&f); err != nil {
				_ = cs.CloseSend()
				return
			}
			if err := cs.SendMsg(&f); err != nil {
				return
			}
		}
	}()
	if md, err := cs.Header(); err == nil {
		_ = ss.SendHeader(md)
	}
	for {
		var f frame
		if err := cs.RecvMsg(&f); err != nil {
			ss.SetTrailer(cs.Trailer())
			if errors.Is(err, io.EOF) {
				return nil
			}
			return gone(err)
		}
		if err := ss.SendMsg(&f); err != nil {
			return err
		}
	}
}

// Close stops serving and kills the provider process.
func (h *Host) Close() {
	hosts.Delete(h)
	h.server.Stop()
	_ = os.Remove(h.sock)
	h.mu.Lock()
	defer h.mu.Unlock()
	h.client.Kill()
}

// CloseAll kills every provider still hosted; for use on the way out.
func CloseAll() {
	hosts.Range(func(h, _ any) bool {
		h.(*Host).Close()
		return true
	})
}
