#!/usr/bin/env bash
set -euo pipefail

# Publishes ObjectBox Generator to NPM
# Usage: publish-to-npm.sh <version> [--files-only]
#   --files-only: Only update package.json files with version, don't publish
# Requires: NPM_TOKEN environment variable

VERSION="${1:-}"
FILES_ONLY="false"

if [[ -z "$VERSION" ]]; then
    echo "Usage: $0 <version> [--files-only]"
    echo "Example: $0 1.2.3"
    echo "  or: $0 1.2.3 --files-only"
    exit 1
fi

if [[ "${2:-}" == "--files-only" ]]; then
    FILES_ONLY="true"
fi

if [[ "$FILES_ONLY" == "false" && -z "${NPM_TOKEN:-}" ]]; then
    echo "Error: NPM_TOKEN environment variable is not set (required for publishing)"
    exit 1
fi

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
NPM_DIR="$REPO_ROOT/npm"
ARTIFACTS_DIR="$REPO_ROOT/artifacts"

if [[ "$FILES_ONLY" == "true" ]]; then
    echo "Updating package.json files to version $VERSION..."
else
    echo "Publishing ObjectBox Generator v$VERSION to NPM..."
    # Configure npm authentication
    echo "//registry.npmjs.org/:_authToken=${NPM_TOKEN}" > ~/.npmrc
fi

# Function to update package.json version
update_version() {
    local pkg_dir="$1"
    local pkg_file="$pkg_dir/package.json"
    
    if [[ ! -f "$pkg_file" ]]; then
        echo "Error: $pkg_file not found"
        exit 1
    fi
    
    # Update version in package.json
    sed -i "s/\"version\": \"[^\"]*\"/\"version\": \"$VERSION\"/" "$pkg_file"
    
    # Update optionalDependencies versions if present
    sed -i "s/\"@objectbox\/generator-linux-x64\": \"[^\"]*\"/\"@objectbox\/generator-linux-x64\": \"$VERSION\"/" "$pkg_file"
    sed -i "s/\"@objectbox\/generator-darwin-universal\": \"[^\"]*\"/\"@objectbox\/generator-darwin-universal\": \"$VERSION\"/" "$pkg_file"
    sed -i "s/\"@objectbox\/generator-win32-x64\": \"[^\"]*\"/\"@objectbox\/generator-win32-x64\": \"$VERSION\"/" "$pkg_file"
}

# Determine npm tag based on version (prerelease versions need explicit tag)
# e.g., "1.2.3-beta" -> "beta", "1.2.3-alpha.1" -> "alpha", "1.2.3" -> "latest"
get_npm_tag() {
    local version="$1"
    if [[ "$version" =~ -([a-zA-Z]+) ]]; then
        echo "${BASH_REMATCH[1]}"
    else
        echo "latest"
    fi
}

NPM_TAG=$(get_npm_tag "$VERSION")
echo "NPM tag: $NPM_TAG"

# Function to publish a package
publish_package() {
    local pkg_dir="$1"
    local pkg_name="$2"
    
    echo "Publishing $pkg_name@$VERSION with tag '$NPM_TAG'..."
    cd "$pkg_dir"
    npm publish --access public --tag "$NPM_TAG"
    echo "Published $pkg_name@$VERSION"
}

# Prepare packages and update versions
LINUX_PKG="$NPM_DIR/generator-linux-x64"
DARWIN_PKG="$NPM_DIR/generator-darwin-universal"
WIN_PKG="$NPM_DIR/generator-win32-x64"
MAIN_PKG="$NPM_DIR/generator"

if [[ "$FILES_ONLY" == "false" ]]; then
    # Extract and prepare Linux x64 package
    echo "Preparing @objectbox/generator-linux-x64..."
    mkdir -p "$LINUX_PKG/bin"
    unzip -o "$ARTIFACTS_DIR/objectbox-generator-Linux.zip" -d "$LINUX_PKG/bin/"
    chmod +x "$LINUX_PKG/bin/objectbox-generator"

    # Extract and prepare macOS universal package
    echo "Preparing @objectbox/generator-darwin-universal..."
    mkdir -p "$DARWIN_PKG/bin"
    unzip -o "$ARTIFACTS_DIR/objectbox-generator-macOS.zip" -d "$DARWIN_PKG/bin/"
    chmod +x "$DARWIN_PKG/bin/objectbox-generator"

    # Extract and prepare Windows x64 package
    echo "Preparing @objectbox/generator-win32-x64..."
    mkdir -p "$WIN_PKG/bin"
    unzip -o "$ARTIFACTS_DIR/objectbox-generator-Windows.zip" -d "$WIN_PKG/bin/"
fi

# Update versions in all packages
update_version "$LINUX_PKG"
update_version "$DARWIN_PKG"
update_version "$WIN_PKG"
update_version "$MAIN_PKG"

if [[ "$FILES_ONLY" == "false" ]]; then
    # Publish platform packages first (order matters due to dependencies)
    publish_package "$LINUX_PKG" "@objectbox/generator-linux-x64"
    publish_package "$DARWIN_PKG" "@objectbox/generator-darwin-universal"
    publish_package "$WIN_PKG" "@objectbox/generator-win32-x64"

    # Wait a bit for npm registry to propagate the platform packages
    echo "Waiting for npm registry to propagate platform packages..."
    sleep 10

    # Publish main package
    publish_package "$MAIN_PKG" "@objectbox/generator"

    echo ""
    echo "Successfully published ObjectBox Generator v$VERSION to NPM!"
    echo "Install with: npm install -g @objectbox/generator"
    echo "Or use with: npx @objectbox/generator"
else
    echo ""
    echo "Updated package.json files to version $VERSION"
    echo "Ready for publishing with: ci/publish-to-npm.sh $VERSION"
fi
