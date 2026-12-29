# HashiCorp's own apt repo, so terraform stays current with apt-get upgrade.
RUN install -d -m 0755 /etc/apt/keyrings \
 && curl -fsSL https://apt.releases.hashicorp.com/gpg | gpg --dearmor -o /etc/apt/keyrings/hashicorp-archive-keyring.gpg \
 && chmod go+r /etc/apt/keyrings/hashicorp-archive-keyring.gpg \
 && echo "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/hashicorp-archive-keyring.gpg] https://apt.releases.hashicorp.com $(. /etc/os-release && echo "$VERSION_CODENAME") main" > /etc/apt/sources.list.d/hashicorp.list \
 && apt-get update \
 && apt-get install -y --no-install-recommends terraform \
 && rm -rf /var/lib/apt/lists/*
# Providers are downloaded once per namespace into the cache volume and shared
# by every working directory. CHECKPOINT_DISABLE stops the version check call
# to checkpoint-api.hashicorp.com, which is not on the allowlist.
ENV TF_PLUGIN_CACHE_DIR=/var/cache/aide/terraform \
    TF_PLUGIN_CACHE_MAY_BREAK_DEPENDENCY_LOCK_FILE=false \
    CHECKPOINT_DISABLE=1
RUN terraform version
