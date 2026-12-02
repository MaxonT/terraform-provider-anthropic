# gpg -> gpg-agent -> gnupg-pkcs11-scd -> libkmsp11 -> Cloud KMS. The private key
# stays in the HSM. A container keeps the runner's socket-activated gpg-agent out
# of the scdaemon routing.

FROM ubuntu:24.04@sha256:186072bba1b2f436cbb91ef2567abca677337cfc786c86e107d25b7072feef0c

ARG LIBKMSP11_VERSION=1.9
ARG LIBKMSP11_SHA256=5397f965073cd5d1e2c43e5148f102f31a7c835902f97eb41c7c9c0f1b876a40

# GitHub-hosted runners sit on Azure, where archive.ubuntu.com can crawl.
RUN sed -i 's|http://archive.ubuntu.com|http://azure.archive.ubuntu.com|g; s|http://security.ubuntu.com|http://azure.archive.ubuntu.com|g' \
      /etc/apt/sources.list.d/ubuntu.sources \
    && apt-get update && apt-get install -y --no-install-recommends \
      gnupg \
      gnupg-pkcs11-scd \
      ca-certificates \
      curl \
    && rm -rf /var/lib/apt/lists/*

RUN curl -fsSL \
      "https://github.com/GoogleCloudPlatform/kms-integrations/releases/download/pkcs11-v${LIBKMSP11_VERSION}/libkmsp11-${LIBKMSP11_VERSION}-linux-amd64.tar.gz" \
      -o /tmp/libkmsp11.tar.gz \
    && echo "${LIBKMSP11_SHA256}  /tmp/libkmsp11.tar.gz" | sha256sum -c - \
    && tar -xzf /tmp/libkmsp11.tar.gz -C /tmp \
    && install -m 644 /tmp/libkmsp11-${LIBKMSP11_VERSION}-linux-amd64/libkmsp11.so /usr/local/lib/ \
    && rm -rf /tmp/libkmsp11*

# The key ring arrives at runtime through KMS_PKCS11_CONFIG.
ENV GNUPGHOME=/root/.gnupg
RUN mkdir -p $GNUPGHOME && chmod 700 $GNUPGHOME \
    && printf '%s\n' \
         'providers kms' \
         'provider-kms-library /usr/local/lib/libkmsp11.so' \
       > $GNUPGHOME/gnupg-pkcs11-scd.conf \
    && printf '%s\n' \
         "scdaemon-program $(which gnupg-pkcs11-scd)" \
       > $GNUPGHOME/gpg-agent.conf

COPY entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh
ENTRYPOINT ["/entrypoint.sh"]
