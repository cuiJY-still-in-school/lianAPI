#!/usr/bin/env bash
#
# lianAPI Installer
# AI-friendly API Gateway - Install script for Linux and macOS
#
set -e

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

# Version
VERSION="1.0.0"

# Default installation paths
INSTALL_DIR="${HOME}/.local/bin"
CONFIG_DIR="${HOME}/.lian"
LIAN_BINARY="lian"

# Options
FORCE=false
UNINSTALL=false
CONNECT_OPENCLAW=false
CONNECT_OPENCODE=false

usage() {
    cat << EOF
lianAPI Installer v${VERSION}

Usage: curl -fsSL https://raw.githubusercontent.com/cuiJY-still-in-school/lianAPI/main/install.sh | bash [options]

Options:
    --install-dir <path>    Installation directory (default: ~/.local/bin)
    --config-dir <path>     Config directory (default: ~/.lian)
    --force                 Force reinstall
    --uninstall             Uninstall lianAPI
    --connect-openclaw       Connect to OpenClaw after install
    --connect-opencode       Connect to OpenCode after install
    -h, --help              Show this help message

Examples:
    # Default install
    curl -fsSL https://raw.githubusercontent.com/cuiJY-still-in-school/lianAPI/main/install.sh | bash

    # Install to custom directory
    curl -fsSL https://raw.githubusercontent.com/cuiJY-still-in-school/lianAPI/main/install.sh | bash -s -- --install-dir /usr/local/bin

    # Install and connect to OpenClaw
    curl -fsSL https://raw.githubusercontent.com/cuiJY-still-in-school/lianAPI/main/install.sh | bash -s -- --connect-openclaw

    # Uninstall
    curl -fsSL https://raw.githubusercontent.com/cuiJY-still-in-school/lianAPI/main/install.sh | bash -s -- --uninstall

EOF
}

log_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

log_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

detect_os() {
    if [[ "$OSTYPE" == "linux-gnu"* ]]; then
        OS="linux"
    elif [[ "$OSTYPE" == "darwin"* ]]; then
        OS="macos"
    else
        log_error "Unsupported operating system: $OSTYPE"
        exit 1
    fi
    log_info "Detected OS: $OS"
}

detect_arch() {
    case $(uname -m) in
        x86_64|amd64)
            ARCH="x86_64"
            ;;
        aarch64|arm64)
            ARCH="arm64"
            ;;
        armv7l)
            ARCH="armv7l"
            ;;
        *)
            log_error "Unsupported architecture: $(uname -m)"
            exit 1
            ;;
    esac
    log_info "Detected architecture: $ARCH"
}

get_download_url() {
    local version=$1
    local os=$2
    local arch=$3
    echo "https://github.com/cuiJY-still-in-school/lianAPI/releases/download/v${version}/lian-${os}-${arch}"
}

check_dependencies() {
    log_info "Checking dependencies..."

    local missing_deps=()

    if [[ "$OS" == "linux" ]]; then
        command -v curl >/dev/null 2>&1 || missing_deps+=("curl")
        command -v tar >/dev/null 2>&1 || missing_deps+=("tar")
    elif [[ "$OS" == "macos" ]]; then
        command -v curl >/dev/null 2>&1 || missing_deps+=("curl")
    fi

    if [[ ${#missing_deps[@]} -gt 0 ]]; then
        log_error "Missing dependencies: ${missing_deps[*]}"
        log_info "Please install them and try again."
        exit 1
    fi

    log_success "All dependencies satisfied"
}

download_binary() {
    local download_url=$1
    local temp_file=$(mktemp)

    log_info "Downloading lianAPI..."
    log_info "URL: $download_url"

    if curl -fsSL --progress-bar -o "$temp_file" "$download_url"; then
        chmod +x "$temp_file"
        log_success "Downloaded successfully"
    else
        rm -f "$temp_file"
        log_error "Failed to download lianAPI"
        log_info "Please check your internet connection and try again."
        exit 1
    fi

    echo "$temp_file"
}

install_binary() {
    local temp_file=$1
    local install_path="${INSTALL_DIR}/${LIAN_BINARY}"

    if [[ -f "$install_path" && "$FORCE" == "false" ]]; then
        log_warn "lianAPI is already installed at $install_path"
        log_info "Use --force to overwrite"
        return 1
    fi

    if [[ ! -d "$INSTALL_DIR" ]]; then
        log_info "Creating installation directory: $INSTALL_DIR"
        mkdir -p "$INSTALL_DIR"
    fi

    log_info "Installing to $install_path"
    mv "$temp_file" "$install_path"

    log_success "lianAPI installed successfully!"
}

install_config() {
    if [[ -d "$CONFIG_DIR" ]]; then
        log_info "Config directory already exists: $CONFIG_DIR"
    else
        log_info "Creating config directory: $CONFIG_DIR"
        mkdir -p "$CONFIG_DIR"
    fi

    local plugins_dir="${CONFIG_DIR}/plugins"
    if [[ ! -d "$plugins_dir" ]]; then
        mkdir -p "$plugins_dir"
        log_info "Created plugins directory: $plugins_dir"
    fi
}

add_to_path() {
    local shell_rc=""
    local path_line="export PATH=\"\${HOME}/.local/bin:\$PATH\""

    case ${SHELL##*/} in
        bash)
            shell_rc="${HOME}/.bashrc"
            ;;
        zsh)
            shell_rc="${HOME}/.zshrc"
            ;;
        fish)
            shell_rc="${HOME}/.config/fish/config.fish"
            ;;
        *)
            shell_rc="${HOME}/.profile"
            ;;
    esac

    if [[ -f "$shell_rc" ]]; then
        if ! grep -q ".local/bin" "$shell_rc" 2>/dev/null; then
            log_info "Adding lianAPI to PATH in $shell_rc"
            echo "" >> "$shell_rc"
            echo "# lianAPI" >> "$shell_rc"
            echo "$path_line" >> "$shell_rc"
            log_success "Added to PATH"
        else
            log_info "lianAPI is already in PATH"
        fi
    else
        log_warn "Could not detect shell config file"
        log_info "Please add ${INSTALL_DIR} to your PATH manually"
    fi
}

download_providers() {
    log_info "Downloading default providers..."

    local providers_dir="${CONFIG_DIR}/providers"
    mkdir -p "$providers_dir"

    local api_url="https://api.github.com/repos/cuiJY-still-in-school/apiproviders/contents"
    local temp_json=$(mktemp)

    if curl -fsSL "$api_url" -o "$temp_json" 2>/dev/null; then
        local count=$(grep -o '"name":' "$temp_json" | wc -l || echo "0")
        log_success "Found $count provider definitions"
    else
        log_warn "Could not fetch provider list, will use built-in providers"
    fi

    rm -f "$temp_json"
}

do_install() {
    detect_os
    detect_arch
    check_dependencies

    local download_url=$(get_download_url "$VERSION" "$OS" "$ARCH")
    local temp_file=$(download_binary "$download_url")
    install_binary "$temp_file"
    install_config
    download_providers
    add_to_path

    log_success ""
    log_success "lianAPI v${VERSION} installed successfully!"
    log_success ""
    log_info "Quick start:"
    log_info "  lian --help              Show help"
    log_info "  lian configure           Configure a provider"
    log_info "  lian start              Start the API server"
    log_info "  lian search <keyword>    Search providers"
    log_info "  lian plugin list         List plugins"
    log_info ""
    log_info "For more information, visit:"
    log_info "  https://github.com/cuiJY-still-in-school/lianAPI"
    log_info ""
}

do_uninstall() {
    log_info "Uninstalling lianAPI..."

    local install_path="${INSTALL_DIR}/${LIAN_BINARY}"

    if [[ -f "$install_path" ]]; then
        rm -f "$install_path"
        log_success "Removed binary: $install_path"
    else
        log_warn "lianAPI binary not found at $install_path"
    fi

    if [[ "$1" == "--remove-config" ]]; then
        if [[ -d "$CONFIG_DIR" ]]; then
            rm -rf "$CONFIG_DIR"
            log_success "Removed config directory: $CONFIG_DIR"
        fi
    else
        log_info "Config directory kept at: $CONFIG_DIR"
        log_info "Use --remove-config to also remove config"
    fi

    log_success "Uninstall complete"
}

connect_openclaw() {
    log_info "Connecting to OpenClaw..."

    local openclaw_dir="${HOME}/.openclaw/skills"
    local lian_skill_src="${CONFIG_DIR}/skills/lian-api"
    local lian_bin="${INSTALL_DIR}/${LIAN_BINARY}"

    if [[ ! -d "$openclaw_dir" ]]; then
        log_warn "OpenClaw not found at $openclaw_dir"
        log_info "Please install OpenClaw first: https://openclaw.ai"
        return 1
    fi

    if [[ ! -d "$lian_skill_src" ]]; then
        if [[ -f "$lian_bin" ]]; then
            local lian_dir=$(dirname "$lian_bin")
            if [[ -d "$lian_dir/skills/lian-api" ]]; then
                lian_skill_src="$lian_dir/skills/lian-api"
            fi
        fi
    fi

    if [[ ! -d "$lian_skill_src" ]]; then
        log_warn "lianAPI skill not found"
        log_info "Please ensure lianAPI is installed correctly"
        return 1
    fi

    mkdir -p "${CONFIG_DIR}/skills"
    if [[ ! -L "${lian_skill_src}" ]]; then
        cp -r "$lian_skill_src" "${CONFIG_DIR}/skills/"
    fi

    local target_dir="${openclaw_dir}/lian-api"
    if [[ -L "$target_dir" || -d "$target_dir" ]]; then
        rm -rf "$target_dir"
    fi

    ln -s "${CONFIG_DIR}/skills/lian-api" "$target_dir"
    log_success "Connected to OpenClaw!"
    log_info "Restart OpenClaw to use lianAPI skill"
}

connect_opencode() {
    log_info "Connecting to OpenCode..."

    local opencode_dir="${HOME}/.opencode"
    local opencode_config="${HOME}/.config/opencode/opencode.json"

    if [[ ! -d "$opencode_dir" ]]; then
        log_warn "OpenCode not found at $opencode_dir"
        log_info "Please install OpenCode first: https://opencode.ai"
        return 1
    fi

    local lian_bin="${INSTALL_DIR}/${LIAN_BINARY}"

    mkdir -p "$(dirname "$opencode_config")"

    local config_json=$(cat << EOF
{
  "mcp": {
    "lian": {
      "type": "local",
      "command": ["${lian_bin}", "mcp"],
      "environment": {},
      "enabled": true
    }
  }
}
EOF
)

    echo "$config_json" > "$opencode_config"
    log_success "Connected to OpenCode!"
    log_info "Run 'opencode mcp list' to verify"
    log_info "Available tools: quicksudo.Execute, quicksudo.VerifyKey, etc."
}

main() {
    if [[ $# -eq 0 ]]; then
        do_install
        exit 0
    fi

    while [[ $# -gt 0 ]]; do
        case $1 in
            --install-dir)
                INSTALL_DIR="$2"
                shift 2
                ;;
            --config-dir)
                CONFIG_DIR="$2"
                shift 2
                ;;
            --force|-f)
                FORCE=true
                shift
                ;;
            --uninstall)
                UNINSTALL=true
                shift
                ;;
            --remove-config)
                REMOVE_CONFIG=true
                shift
                ;;
            --connect-openclaw)
                CONNECT_OPENCLAW=true
                shift
                ;;
            --connect-opencode)
                CONNECT_OPENCODE=true
                shift
                ;;
            -h|--help)
                usage
                exit 0
                ;;
            *)
                log_error "Unknown option: $1"
                usage
                exit 1
                ;;
        esac
    done

    if [[ "$UNINSTALL" == "true" ]]; then
        do_uninstall "$REMOVE_CONFIG"
    else
        do_install

        if [[ "$CONNECT_OPENCLAW" == "true" ]]; then
            echo ""
            connect_openclaw
        fi

        if [[ "$CONNECT_OPENCODE" == "true" ]]; then
            echo ""
            connect_opencode
        fi
    fi
}

main "$@"