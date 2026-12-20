FROM archlinux:base@sha256:63c7b061c0c001cb7ce4f8d11b63d351c23e7f97121bc5c8bd5d9f431e615d7d AS image

# Declare each ARG right above the step that uses it: changing one rebuilds every
# RUN after its declaration, used or not.

SHELL ["/bin/bash", "-o", "pipefail", "-c"]

ENV LANG=C.UTF-8

# DisableSandbox: pacman 7 drops to the 'alpm' user behind seccomp/Landlock to
# download, which fails under emulated and nested builds. Build-time only.
# Both are [options] directives, so they go into that section, not at the end.
RUN printf '%s\n' \
        'NoExtract = usr/share/doc/*' \
        'NoExtract = usr/share/man/* !usr/share/man/man1/*' \
        'NoExtract = usr/share/locale/* !usr/share/locale/en*/*' \
        'NoExtract = usr/share/i18n/*' \
        'DisableSandbox' \
        > /tmp/pacman-opts \
    && sed -i '/^\[options\]/r /tmp/pacman-opts' /etc/pacman.conf \
    && rm -f /tmp/pacman-opts

# archlinux:base is rebuilt weekly; refresh the keyring first or signatures fail
# on any package newer than the snapshot. Everything else comes from mise below.
RUN pacman -Sy --noconfirm archlinux-keyring \
    && pacman -Su --noconfirm \
    && pacman -S --noconfirm --needed \
        gcc make pkgconf \
        git git-lfs github-cli openssh \
        curl wget jq less tree rsync unzip zip which man-db htop \
        zsh tmux nodejs npm python chezmoi postgresql-libs \
    && pacman -Scc --noconfirm \
    && rm -rf /var/cache/pacman/pkg/* /var/lib/pacman/sync/* \
    && git --version \
    && chezmoi --version

RUN groupadd --gid 1001 dev \
    && useradd --uid 1001 --gid dev --create-home --shell /usr/bin/zsh dev \
    && mkdir /workspace \
    && chown dev:dev /workspace

ENV PATH=/home/dev/.local/bin:/usr/local/bin:/usr/bin:/bin

USER dev
WORKDIR /workspace

RUN curl -fsSL https://mise.run | sh && mise --version

# The largest tools get their own layers, ahead of the dotfiles, so a dotfiles
# change does not make every node pull them again. Versions must match the
# dotfiles' mise config, or the last layer installs a second copy. The token
# only lifts GitHub's anonymous API limit, which the tool list exceeds.
RUN --mount=type=secret,id=github_token,uid=1001 \
    GITHUB_TOKEN="$(cat /run/secrets/github_token 2>/dev/null || true)" \
    && export GITHUB_TOKEN \
    && mise install --yes \
        python@3.14 uv node@24 go java maven cmake bun@1.3.14 \
    && rm -rf ~/.cache

RUN --mount=type=secret,id=github_token,uid=1001 \
    GITHUB_TOKEN="$(cat /run/secrets/github_token 2>/dev/null || true)" \
    && export GITHUB_TOKEN \
    && mise install --yes \
        awscli aws-sam-cli eksctl gcloud pulumi infracost \
        opentofu terraform@1.15.8 \
    && rm -rf ~/.cache

RUN --mount=type=secret,id=github_token,uid=1001 \
    GITHUB_TOKEN="$(cat /run/secrets/github_token 2>/dev/null || true)" \
    && export GITHUB_TOKEN \
    && mise install --yes \
        kubectl kubectx kubie k9s kind helm kustomize kubebuilder argocd talosctl \
    && rm -rf ~/.cache

ENV PATH=/home/dev/.local/bin:/home/dev/.local/share/mise/shims:/usr/local/bin:/usr/bin:/bin

# swibrow/dotfiles commit to bake in; bump it to rebuild with newer tools.
ARG DOTFILES_REVISION=1949561f86e45bdc93aa7da2486da93463914e06

# Applying the dotfiles installs every remaining tool in their mise config. The
# branch stays checked out, so `chezmoi update` can catch up at runtime.
RUN --mount=type=secret,id=github_token,uid=1001 \
    GITHUB_TOKEN="$(cat /run/secrets/github_token 2>/dev/null || true)" \
    && export GITHUB_TOKEN \
    && chezmoi init \
        --promptString "Git email=15628653+swibrow@users.noreply.github.com" \
        --promptString "Git user name=Samuel" \
        --promptString "GPG signing key=" \
        --promptString "Profile (arch, linux-dev, container)=container" \
        https://github.com/swibrow/dotfiles.git \
    && git -C "$(chezmoi source-path)" reset --hard "${DOTFILES_REVISION}" \
    && chezmoi apply --force \
    && test -z "$(mise ls --global --missing --no-header)" \
    && mise exec -- go clean -modcache \
    && rm -rf ~/.cache ~/.npm

USER root

# renovate: datasource=npm depName=@anthropic-ai/claude-code
ARG CLAUDE_CODE_VERSION=2.1.353
# renovate: datasource=npm depName=@openai/codex
ARG CODEX_VERSION=0.179.0
# renovate: datasource=npm depName=@google/gemini-cli
ARG GEMINI_CLI_VERSION=0.74.1
# renovate: datasource=npm depName=@earendil-works/pi-coding-agent
ARG PI_VERSION=1.10.0

# The agents change most often, so they come last and an update rebuilds only this
# layer. PATH skips the mise shims, which would put them in the mise node.
# claude-code fetches its platform-native binary in postinstall, which recent
# npm blocks by default; it is opted in explicitly rather than globally.
RUN export PATH=/usr/local/bin:/usr/bin:/bin \
    && npm install -g --no-fund --no-audit \
        --allow-scripts=@anthropic-ai/claude-code \
        "@anthropic-ai/claude-code@${CLAUDE_CODE_VERSION}" \
        "@openai/codex@${CODEX_VERSION}" \
        "@google/gemini-cli@${GEMINI_CLI_VERSION}" \
        "@earendil-works/pi-coding-agent@${PI_VERSION}" \
    && npm cache clean --force \
    && claude --version \
    && codex --version \
    && gemini --version \
    && pi --version

USER dev

LABEL org.opencontainers.image.description="Terminal-only Arch Linux dev container with swibrow/dotfiles, their mise toolchain, and AI coding agents"

CMD ["zsh"]

# CI builds this stage on PRs to run the metadata `test` command without exporting
# the image. The stage below stays last, so a default build skips it.
FROM image AS test
ARG TEST_CMD=true
RUN sh -c "${TEST_CMD}"

FROM image
