#!/bin/bash
# Branch Cleanup Script for VAS Repository
# This script deletes all stale branches identified during repository cleanup

set -e

echo "🧹 VAS Repository Branch Cleanup"
echo "================================"
echo ""
echo "This will delete 44 stale branches:"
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

echo ""
echo "📋 Step 1/4: Deleting merged branches..."
git push origin --delete \
  claude/refactor-messaging-performance-01LHue81GPNtq6CxUxbWUs6H \
  codex/develop-concurrent-smsc-app-in-golang-1otk9l \
  codex/develop-concurrent-smsc-app-in-golang-5mhhay \
  codex/update-documentation-and-code-for-product-analysis-p3u56z \
  2>/dev/null || echo "⚠️  Some merged branches may already be deleted"

echo ""
echo "📋 Step 2/4: Deleting unmerged codex branches (batch 1/2)..."
git push origin --delete \
  codex/develop-concurrent-smsc-app-in-golang \
  codex/develop-concurrent-smsc-app-in-golang-2df0gx \
  codex/develop-concurrent-smsc-app-in-golang-xbapug \
  codex/update-documentation-and-code-for-product-analysis \
  codex/update-documentation-and-code-for-product-analysis-7ltjdf \
  codex/update-documentation-and-code-for-product-analysis-85aowe \
  codex/update-documentation-and-code-for-product-analysis-8rj1zp \
  codex/update-documentation-and-code-for-product-analysis-9mjzwz \
  codex/update-documentation-and-code-for-product-analysis-9olvv7 \
  codex/update-documentation-and-code-for-product-analysis-aklu7v \
  2>/dev/null || echo "⚠️  Some codex branches may already be deleted"

echo ""
echo "📋 Step 2/4: Deleting unmerged codex branches (batch 2/2)..."
git push origin --delete \
  codex/update-documentation-and-code-for-product-analysis-as56li \
  codex/update-documentation-and-code-for-product-analysis-em2frh \
  codex/update-documentation-and-code-for-product-analysis-ie3xgs \
  codex/update-documentation-and-code-for-product-analysis-ngh3ny \
  codex/update-documentation-and-code-for-product-analysis-oqu258 \
  codex/update-documentation-and-code-for-product-analysis-pph015 \
  codex/update-documentation-and-code-for-product-analysis-ucy6k1 \
  codex/update-documentation-and-code-for-product-analysis-wdymc6 \
  codex/update-documentation-and-code-for-product-analysis-xft0n6 \
  codex/update-documentation-and-code-for-product-analysis-xo8vkh \
  2>/dev/null || echo "⚠️  Some codex branches may already be deleted"

echo ""
echo "📋 Step 3/4: Deleting dependabot Docker branches..."
git push origin --delete \
  dependabot/docker/project-catalyst/services/compliance-service/golang-1.25-alpine \
  dependabot/docker/project-catalyst/services/firewall-service/golang-1.25-alpine \
  dependabot/docker/project-catalyst/services/interactive-gateway/golang-1.25-alpine \
  dependabot/docker/project-catalyst/services/sdp-core/golang-1.25-alpine \
  dependabot/docker/project-catalyst/services/umh-core/golang-1.25-alpine \
  2>/dev/null || echo "⚠️  Some dependabot branches may already be deleted"

echo ""
echo "📋 Step 4/4: Deleting dependabot GitHub Actions branches..."
git push origin --delete \
  dependabot/github_actions/actions/upload-artifact-5 \
  dependabot/github_actions/azure/k8s-set-context-4 \
  dependabot/github_actions/docker/build-push-action-6 \
  dependabot/github_actions/golangci/golangci-lint-action-9 \
  dependabot/github_actions/softprops/action-gh-release-2 \
  2>/dev/null || echo "⚠️  Some dependabot branches may already be deleted"

echo ""
echo "📋 Step 4/4: Deleting dependabot npm branches (batch 1/2)..."
git push origin --delete \
  dependabot/npm_and_yarn/project-catalyst/ui/dashboard-main/eslint-9.39.1 \
  dependabot/npm_and_yarn/project-catalyst/ui/dashboard-main/react-19.2.0 \
  dependabot/npm_and_yarn/project-catalyst/ui/dashboard-main/react-dom-19.2.0 \
  dependabot/npm_and_yarn/project-catalyst/ui/dashboard-main/react-router-dom-7.9.6 \
  dependabot/npm_and_yarn/project-catalyst/ui/dashboard-main/types/react-dom-19.2.3 \
  dependabot/npm_and_yarn/project-catalyst/ui/dashboard-main/typescript-eslint/parser-8.46.4 \
  dependabot/npm_and_yarn/project-catalyst/ui/dashboard-main/vite-7.2.2 \
  dependabot/npm_and_yarn/project-catalyst/ui/dashboard-main/vitejs/plugin-react-5.1.1 \
  2>/dev/null || echo "⚠️  Some dependabot branches may already be deleted"

echo ""
echo "📋 Step 4/4: Deleting dependabot npm branches (batch 2/2)..."
git push origin --delete \
  dependabot/npm_and_yarn/project-catalyst/ui/visual-flow-builder/react-19.2.0 \
  dependabot/npm_and_yarn/project-catalyst/ui/visual-flow-builder/react-dom-19.2.0 \
  dependabot/npm_and_yarn/project-catalyst/ui/visual-flow-builder/types/react-19.2.5 \
  dependabot/npm_and_yarn/project-catalyst/ui/visual-flow-builder/types/react-dom-19.2.3 \
  dependabot/npm_and_yarn/project-catalyst/ui/visual-flow-builder/vite-7.2.2 \
  dependabot/npm_and_yarn/project-catalyst/ui/visual-flow-builder/vitejs/plugin-react-5.1.1 \
  2>/dev/null || echo "⚠️  Some dependabot branches may already be deleted"

echo ""
echo "🧹 Cleaning up local tracking branches..."
git fetch --prune

echo ""
echo "✅ Branch cleanup complete!"
echo ""
echo "📊 Remaining branches:"
git branch -r | grep -v "HEAD" | wc -l
echo ""
git branch -r
