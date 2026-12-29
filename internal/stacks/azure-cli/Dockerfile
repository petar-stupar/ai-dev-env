# Microsoft's apt repo; it has amd64 and arm64 builds for Ubuntu 24.04.
RUN install -d -m 0755 /etc/apt/keyrings \
 && curl -fsSL https://packages.microsoft.com/keys/microsoft.asc | gpg --dearmor -o /etc/apt/keyrings/microsoft.gpg \
 && chmod go+r /etc/apt/keyrings/microsoft.gpg \
 && echo "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/microsoft.gpg] https://packages.microsoft.com/repos/azure-cli/ $(. /etc/os-release && echo "$VERSION_CODENAME") main" > /etc/apt/sources.list.d/azure-cli.list \
 && apt-get update \
 && apt-get install -y --no-install-recommends azure-cli \
 && rm -rf /var/lib/apt/lists/*

# Extensions baked into the image: a space-separated list of extension names.
# They go into a system directory, outside the credentials volume, so a
# rebuild refreshes them. `az extension add` inside the container installs
# into the user directory under AZURE_CONFIG_DIR instead, which is on the
# credentials volume and survives reset, rebuilds and clone.
ARG AZ_EXTENSIONS="azure-devops"
ENV AZURE_EXTENSION_SYS_DIR=/opt/az/sys-extensions
RUN set -eu; \
    mkdir -p "$AZURE_EXTENSION_SYS_DIR"; \
    for ext in $AZ_EXTENSIONS; do \
        AZURE_CONFIG_DIR=/tmp/az-build az extension add --system --name "$ext" --yes --only-show-errors; \
    done; \
    rm -rf /tmp/az-build

# The az login (tokens, profile, config) must persist, so its config dir lives
# on the credentials volume. No telemetry, and no survey or upgrade prompts.
ENV AZURE_CONFIG_DIR=/home/agent/.credentials/azure \
    AZURE_CORE_COLLECT_TELEMETRY=no \
    AZURE_CORE_SURVEY_MESSAGE=no
RUN AZURE_CONFIG_DIR=/tmp/az-build az version --output none && rm -rf /tmp/az-build
