#!/bin/bash
# Branch Cleanup Script using GitHub CLI
# Alternative method using gh API

set -e

echo "🧹 VAS Repository Branch Cleanup (GitHub CLI)"
echo "=============================================="
echo ""

# Check if gh is installed
if ! command -v gh &> /dev/null; then
    echo "❌ GitHub CLI (gh) is not installed."
    echo "Install it with: brew install gh"
    echo "Or visit: https://cli.github.com/"
    exit 1
fi

# Check authentication
if ! gh auth status &> /dev/null; then
    echo "❌ Not authenticated with GitHub CLI"
    echo "Run: gh auth login"
    exit 1
fi

echo "This will delete 44 stale branches using GitHub API:"
echo "  - 4 merged branches"
echo "  - 17 unmerged codex branches"
echo "  - 23 unmerged dependabot branches"
echo ""
read -p "Continue? (y/N) " -n 1 -r
echo
if [[ ! $REPLY =~ ^[Yy]$ ]]; then
    echo "Aborted."
    exit 1
fi

REPO="abiolaogu/VAS"
DELETED=0
FAILED=0

delete_branch() {
    local branch=$1
    echo "Deleting: $branch"
    if gh api "repos/$REPO/git/refs/heads/$branch" -X DELETE 2>/dev/null; then
        ((DELETED++))
        echo "  ✅ Deleted"
    else
        ((FAILED++))
        echo "  ⚠️  Failed (may not exist)"
    fi
}

echo ""
echo "📋 Deleting merged branches..."
delete_branch "claude/refactor-messaging-performance-01LHue81GPNtq6CxUxbWUs6H"
delete_branch "codex/develop-concurrent-smsc-app-in-golang-1otk9l"
delete_branch "codex/develop-concurrent-smsc-app-in-golang-5mhhay"
delete_branch "codex/update-documentation-and-code-for-product-analysis-p3u56z"

echo ""
echo "📋 Deleting unmerged codex branches..."
delete_branch "codex/develop-concurrent-smsc-app-in-golang"
delete_branch "codex/develop-concurrent-smsc-app-in-golang-2df0gx"
delete_branch "codex/develop-concurrent-smsc-app-in-golang-xbapug"
delete_branch "codex/update-documentation-and-code-for-product-analysis"
delete_branch "codex/update-documentation-and-code-for-product-analysis-7ltjdf"
delete_branch "codex/update-documentation-and-code-for-product-analysis-85aowe"
delete_branch "codex/update-documentation-and-code-for-product-analysis-8rj1zp"
delete_branch "codex/update-documentation-and-code-for-product-analysis-9mjzwz"
delete_branch "codex/update-documentation-and-code-for-product-analysis-9olvv7"
delete_branch "codex/update-documentation-and-code-for-product-analysis-aklu7v"
delete_branch "codex/update-documentation-and-code-for-product-analysis-as56li"
delete_branch "codex/update-documentation-and-code-for-product-analysis-em2frh"
delete_branch "codex/update-documentation-and-code-for-product-analysis-ie3xgs"
delete_branch "codex/update-documentation-and-code-for-product-analysis-ngh3ny"
delete_branch "codex/update-documentation-and-code-for-product-analysis-oqu258"
delete_branch "codex/update-documentation-and-code-for-product-analysis-pph015"
delete_branch "codex/update-documentation-and-code-for-product-analysis-ucy6k1"
delete_branch "codex/update-documentation-and-code-for-product-analysis-wdymc6"
delete_branch "codex/update-documentation-and-code-for-product-analysis-xft0n6"
delete_branch "codex/update-documentation-and-code-for-product-analysis-xo8vkh"

echo ""
echo "📋 Deleting dependabot branches..."
delete_branch "dependabot/docker/project-catalyst/services/compliance-service/golang-1.25-alpine"
delete_branch "dependabot/docker/project-catalyst/services/firewall-service/golang-1.25-alpine"
delete_branch "dependabot/docker/project-catalyst/services/interactive-gateway/golang-1.25-alpine"
delete_branch "dependabot/docker/project-catalyst/services/sdp-core/golang-1.25-alpine"
delete_branch "dependabot/docker/project-catalyst/services/umh-core/golang-1.25-alpine"
delete_branch "dependabot/github_actions/actions/upload-artifact-5"
delete_branch "dependabot/github_actions/azure/k8s-set-context-4"
delete_branch "dependabot/github_actions/docker/build-push-action-6"
delete_branch "dependabot/github_actions/golangci/golangci-lint-action-9"
delete_branch "dependabot/github_actions/softprops/action-gh-release-2"
delete_branch "dependabot/npm_and_yarn/project-catalyst/ui/dashboard-main/eslint-9.39.1"
delete_branch "dependabot/npm_and_yarn/project-catalyst/ui/dashboard-main/react-19.2.0"
delete_branch "dependabot/npm_and_yarn/project-catalyst/ui/dashboard-main/react-dom-19.2.0"
delete_branch "dependabot/npm_and_yarn/project-catalyst/ui/dashboard-main/react-router-dom-7.9.6"
delete_branch "dependabot/npm_and_yarn/project-catalyst/ui/dashboard-main/types/react-dom-19.2.3"
delete_branch "dependabot/npm_and_yarn/project-catalyst/ui/dashboard-main/typescript-eslint/parser-8.46.4"
delete_branch "dependabot/npm_and_yarn/project-catalyst/ui/dashboard-main/vite-7.2.2"
delete_branch "dependabot/npm_and_yarn/project-catalyst/ui/dashboard-main/vitejs/plugin-react-5.1.1"
delete_branch "dependabot/npm_and_yarn/project-catalyst/ui/visual-flow-builder/react-19.2.0"
delete_branch "dependabot/npm_and_yarn/project-catalyst/ui/visual-flow-builder/react-dom-19.2.0"
delete_branch "dependabot/npm_and_yarn/project-catalyst/ui/visual-flow-builder/types/react-19.2.5"
delete_branch "dependabot/npm_and_yarn/project-catalyst/ui/visual-flow-builder/types/react-dom-19.2.3"
delete_branch "dependabot/npm_and_yarn/project-catalyst/ui/visual-flow-builder/vite-7.2.2"
delete_branch "dependabot/npm_and_yarn/project-catalyst/ui/visual-flow-builder/vitejs/plugin-react-5.1.1"

echo ""
echo "✅ Cleanup complete!"
echo "📊 Summary:"
echo "  - Deleted: $DELETED branches"
echo "  - Failed: $FAILED branches"
echo ""
echo "🧹 Cleaning up local tracking branches..."
git fetch --prune
echo ""
echo "Remaining remote branches:"
git branch -r | grep -v "HEAD" | wc -l
