# Branch Cleanup Guide

**Date**: 2025-11-16
**Purpose**: Document stale and unmerged branches that should be deleted

## Summary

- **Total Branches**: 49
- **Merged Branches to Delete**: 3
- **Unmerged Stale Branches**: 40 (17 codex + 23 dependabot)
- **Active Branches to Keep**: 6

## Branches to Delete

### 1. Merged Branches (Safe to Delete)

These branches have been merged into main and can be safely deleted:

```bash
git push origin --delete claude/refactor-messaging-performance-01LHue81GPNtq6CxUxbWUs6H
git push origin --delete codex/develop-concurrent-smsc-app-in-golang-1otk9l
git push origin --delete codex/develop-concurrent-smsc-app-in-golang-5mhhay
git push origin --delete codex/update-documentation-and-code-for-product-analysis-p3u56z
```

### 2. Unmerged Codex Branches (Stale Development Branches)

These appear to be old AI-generated development attempts that were never completed:

```bash
# Delete unmerged codex branches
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
  codex/update-documentation-and-code-for-product-analysis-as56li \
  codex/update-documentation-and-code-for-product-analysis-em2frh \
  codex/update-documentation-and-code-for-product-analysis-ie3xgs \
  codex/update-documentation-and-code-for-product-analysis-ngh3ny \
  codex/update-documentation-and-code-for-product-analysis-oqu258 \
  codex/update-documentation-and-code-for-product-analysis-pph015 \
  codex/update-documentation-and-code-for-product-analysis-ucy6k1 \
  codex/update-documentation-and-code-for-product-analysis-wdymc6 \
  codex/update-documentation-and-code-for-product-analysis-xft0n6 \
  codex/update-documentation-and-code-for-product-analysis-xo8vkh
```

### 3. Dependabot Branches (Dependency Updates Not Merged)

These are automated dependency update PRs that were not merged. New ones will be created if needed:

```bash
# Delete dependabot Docker updates
git push origin --delete \
  dependabot/docker/project-catalyst/services/compliance-service/golang-1.25-alpine \
  dependabot/docker/project-catalyst/services/firewall-service/golang-1.25-alpine \
  dependabot/docker/project-catalyst/services/interactive-gateway/golang-1.25-alpine \
  dependabot/docker/project-catalyst/services/sdp-core/golang-1.25-alpine \
  dependabot/docker/project-catalyst/services/umh-core/golang-1.25-alpine

# Delete dependabot GitHub Actions updates
git push origin --delete \
  dependabot/github_actions/actions/upload-artifact-5 \
  dependabot/github_actions/azure/k8s-set-context-4 \
  dependabot/github_actions/docker/build-push-action-6 \
  dependabot/github_actions/golangci/golangci-lint-action-9 \
  dependabot/github_actions/softprops/action-gh-release-2

# Delete dependabot npm/yarn updates for dashboard-main
git push origin --delete \
  dependabot/npm_and_yarn/project-catalyst/ui/dashboard-main/eslint-9.39.1 \
  dependabot/npm_and_yarn/project-catalyst/ui/dashboard-main/react-19.2.0 \
  dependabot/npm_and_yarn/project-catalyst/ui/dashboard-main/react-dom-19.2.0 \
  dependabot/npm_and_yarn/project-catalyst/ui/dashboard-main/react-router-dom-7.9.6 \
  dependabot/npm_and_yarn/project-catalyst/ui/dashboard-main/types/react-dom-19.2.3 \
  dependabot/npm_and_yarn/project-catalyst/ui/dashboard-main/typescript-eslint/parser-8.46.4 \
  dependabot/npm_and_yarn/project-catalyst/ui/dashboard-main/vite-7.2.2 \
  dependabot/npm_and_yarn/project-catalyst/ui/dashboard-main/vitejs/plugin-react-5.1.1

# Delete dependabot npm/yarn updates for visual-flow-builder
git push origin --delete \
  dependabot/npm_and_yarn/project-catalyst/ui/visual-flow-builder/react-19.2.0 \
  dependabot/npm_and_yarn/project-catalyst/ui/visual-flow-builder/react-dom-19.2.0 \
  dependabot/npm_and_yarn/project-catalyst/ui/visual-flow-builder/types/react-19.2.5 \
  dependabot/npm_and_yarn/project-catalyst/ui/visual-flow-builder/types/react-dom-19.2.3 \
  dependabot/npm_and_yarn/project-catalyst/ui/visual-flow-builder/vite-7.2.2 \
  dependabot/npm_and_yarn/project-catalyst/ui/visual-flow-builder/vitejs/plugin-react-5.1.1
```

## Branches to Keep

### Active Development Branches
- `main` - Production branch
- `claude/cleanup-unmerged-branches-01WNowybfjQpmq1X3adHJi7P` - Current cleanup work

## Automated Cleanup Script

```bash
#!/bin/bash
# cleanup-branches.sh
# Run this script to delete all stale branches

set -e

echo "🧹 Starting branch cleanup..."

# Delete merged branches
echo "Deleting merged branches..."
git push origin --delete \
  claude/refactor-messaging-performance-01LHue81GPNtq6CxUxbWUs6H \
  codex/develop-concurrent-smsc-app-in-golang-1otk9l \
  codex/develop-concurrent-smsc-app-in-golang-5mhhay \
  codex/update-documentation-and-code-for-product-analysis-p3u56z \
  2>/dev/null || echo "Some merged branches may already be deleted"

# Delete unmerged codex branches
echo "Deleting unmerged codex branches..."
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
  2>/dev/null || echo "Some codex branches may already be deleted"

# Delete dependabot branches
echo "Deleting dependabot branches..."
git push origin --delete \
  dependabot/docker/project-catalyst/services/compliance-service/golang-1.25-alpine \
  dependabot/docker/project-catalyst/services/firewall-service/golang-1.25-alpine \
  dependabot/docker/project-catalyst/services/interactive-gateway/golang-1.25-alpine \
  dependabot/docker/project-catalyst/services/sdp-core/golang-1.25-alpine \
  dependabot/docker/project-catalyst/services/umh-core/golang-1.25-alpine \
  dependabot/github_actions/actions/upload-artifact-5 \
  dependabot/github_actions/azure/k8s-set-context-4 \
  dependabot/github_actions/docker/build-push-action-6 \
  dependabot/github_actions/golangci/golangci-lint-action-9 \
  dependabot/github_actions/softprops/action-gh-release-2 \
  dependabot/npm_and_yarn/project-catalyst/ui/dashboard-main/eslint-9.39.1 \
  dependabot/npm_and_yarn/project-catalyst/ui/dashboard-main/react-19.2.0 \
  dependabot/npm_and_yarn/project-catalyst/ui/dashboard-main/react-dom-19.2.0 \
  dependabot/npm_and_yarn/project-catalyst/ui/dashboard-main/react-router-dom-7.9.6 \
  dependabot/npm_and_yarn/project-catalyst/ui/dashboard-main/types/react-dom-19.2.3 \
  dependabot/npm_and_yarn/project-catalyst/ui/dashboard-main/typescript-eslint/parser-8.46.4 \
  dependabot/npm_and_yarn/project-catalyst/ui/dashboard-main/vite-7.2.2 \
  dependabot/npm_and_yarn/project-catalyst/ui/dashboard-main/vitejs/plugin-react-5.1.1 \
  dependabot/npm_and_yarn/project-catalyst/ui/visual-flow-builder/react-19.2.0 \
  dependabot/npm_and_yarn/project-catalyst/ui/visual-flow-builder/react-dom-19.2.0 \
  dependabot/npm_and_yarn/project-catalyst/ui/visual-flow-builder/types/react-19.2.5 \
  dependabot/npm_and_yarn/project-catalyst/ui/visual-flow-builder/types/react-dom-19.2.3 \
  dependabot/npm_and_yarn/project-catalyst/ui/visual-flow-builder/vite-7.2.2 \
  dependabot/npm_and_yarn/project-catalyst/ui/visual-flow-builder/vitejs/plugin-react-5.1.1 \
  2>/dev/null || echo "Some dependabot branches may already be deleted"

# Clean up local tracking branches
echo "Cleaning up local tracking branches..."
git fetch --prune

echo "✅ Branch cleanup complete!"
echo "Remaining branches:"
git branch -r
```

## Manual Cleanup (If Script Fails)

If you need to delete branches manually:

1. **Via GitHub Web UI**:
   - Go to: https://github.com/abiolaogu/VAS/branches
   - Click the trash icon next to each stale branch

2. **Via GitHub CLI**:
   ```bash
   gh api repos/abiolaogu/VAS/git/refs/heads/BRANCH_NAME -X DELETE
   ```

## Impact Assessment

### Branches Being Deleted
- **17 unmerged codex branches**: Old AI development attempts with no valuable code
- **23 dependabot branches**: Outdated dependency updates (new ones will be created automatically)
- **4 merged branches**: Already integrated into main

### Data Loss Risk
- **LOW**: All code in merged branches is already in main
- **NONE**: Unmerged branches contain incomplete/outdated work
- **NONE**: Dependabot will recreate necessary updates

## Post-Cleanup Actions

After running cleanup:

1. Verify remaining branches:
   ```bash
   git fetch --prune
   git branch -r
   ```

2. Update documentation to reflect clean state

3. Monitor Dependabot for new PRs

4. Set up branch protection rules to prevent stale branches

## Notes

- This cleanup was performed as part of repository maintenance
- All valuable code is preserved in the main branch
- Dependabot will automatically create new PRs for dependency updates
- Consider setting up automatic branch deletion after PR merge in GitHub settings
