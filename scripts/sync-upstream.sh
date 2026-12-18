#!/usr/bin/env bash
# Merges a release of the upstream project into the current branch of this fork.
# The merge is committed only after the checks pass, and nothing is ever pushed.
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"

readonly generated_files=(':(glob)backend/**/*.gen.go' 'frontend/src/shared/api/schema.gen.ts')
readonly frontend_tests=(src/pages/dashboard src/app src/shared/i18n src/shared/navigation)
readonly backend_tests=(./internal/modules/dashboard/... ./migrations/...)

print_usage() {
    cat <<'USAGE'
Usage: scripts/sync-upstream.sh [<tag>]
       scripts/sync-upstream.sh --continue

  <tag>       The upstream release to merge, the latest one by default
  --continue  Finish a merge after resolving its conflicts or fixing a failed check

To give up on a merge that is not committed yet, run `git merge --abort`.
USAGE
}

fail() {
    printf '\nsync-upstream: %s\n' "$1" >&2
    exit 1
}

print_step() {
    printf '\n==> %s\n' "$1"
}

is_merging() {
    git rev-parse --quiet --verify MERGE_HEAD >/dev/null
}

require_development_environment() {
    [[ "$(uname -s)" == Linux ]] || fail "run this in the development VM, see docs/how-to-setup-vm.md."
    command -v mise >/dev/null || fail "mise is not on PATH."
    docker info >/dev/null 2>&1 || fail "Docker does not answer. The backend tests need it."
}

require_clean_checkout() {
    local changes
    changes=$(git status --porcelain)
    [[ -z "$changes" ]] || fail "commit, stash or remove these changes first:
$changes"
}

get_latest_release() {
    git tag --merged upstream/main --sort=-version:refname --list 'v[0-9]*' | grep -v -- '-' | head -n 1
}

# rerere remembers how a conflict was resolved and repeats it the next time.
git_with_rerere() {
    git -c rerere.enabled=true "$@"
}

start_merge() {
    local release=$1

    # A conflict also makes `git merge` fail, so MERGE_HEAD tells it from a merge that did not start.
    if ! git_with_rerere merge --no-ff --no-commit "$release"; then
        is_merging || fail "git could not start the merge, see its message above."
    fi
}

# Generated files are rebuilt from the merged contract, so either side of their conflict will do.
take_upstream_generated_files() {
    local file
    while IFS= read -r file; do
        if git cat-file -e "MERGE_HEAD:$file" 2>/dev/null; then
            git checkout --quiet --theirs -- "$file"
            git add -- "$file"
        else
            git rm --quiet --force -- "$file"
        fi
    done < <(git diff --name-only --diff-filter=U -- "${generated_files[@]}")
}

require_resolved_conflicts() {
    local conflicts
    conflicts=$(git diff --name-only --diff-filter=U)
    [[ -z "$conflicts" ]] || fail "resolve the conflicts in these files, \`git add\` them and run \`scripts/sync-upstream.sh --continue\`:
$conflicts"
}

# A release may pin other tool versions than the ones installed for the previous one.
install_dependencies() {
    mise install --locked --include-task-tools
    mise exec -- pnpm --dir frontend install --frozen-lockfile
}

regenerate_files() {
    mise run generate-api
    git add --all -- "${generated_files[@]}"
}

# Every checkout on the machine shares this server, so the script never stops it. Compose refuses to
# start a container that another checkout created, hence the plain `docker start` first.
start_test_database() {
    docker start backend-db-test >/dev/null 2>&1 ||
        mise exec -- docker compose up --detach --no-recreate backend-db-test ||
        return 1

    timeout 60 bash -c 'until docker exec backend-db-test pg_isready --quiet --username postgres; do sleep 1; done'
}

test_backend() {
    start_test_database &&
        TESTCONTAINERS_RYUK_DISABLED=true mise exec -- go -C backend test -count=1 "${backend_tests[@]}"
}

run_checks() {
    local failed_checks=()

    print_step "Linting"
    # Unbounded, the Go linter alone takes over 3 GB and a small VM kills it.
    GOGC=50 GOMEMLIMIT=2GiB mise run --jobs 1 lint || failed_checks+=("lint")

    print_step "Testing the frontend"
    mise exec -- pnpm --dir frontend exec vitest run "${frontend_tests[@]}" || failed_checks+=("frontend tests")

    print_step "Testing the backend"
    test_backend || failed_checks+=("backend tests")

    if [[ ${#failed_checks[@]} -gt 0 ]]; then
        fail "these checks failed: $(printf '%s, ' "${failed_checks[@]}" | sed 's/, $//'). The merge is not committed. Fix the code, \`git add\` it and run \`scripts/sync-upstream.sh --continue\`."
    fi
}

commit_merge() {
    local release unstaged
    release=$(git describe --tags --always MERGE_HEAD)

    # The checks read the working tree, so a file left out of the commit would go in unchecked.
    unstaged=$(git diff --name-only; git ls-files --others --exclude-standard)
    [[ -z "$unstaged" ]] || fail "the checks passed, but these changes are not staged. \`git add\` or undo them and run \`scripts/sync-upstream.sh --continue\`:
$unstaged"

    git_with_rerere commit --quiet --message "Merge upstream $release"
    print_step "Merged upstream $release into $(git branch --show-current). Nothing was pushed."
}

main() {
    local release=""

    case "${1:-}" in
        -h | --help)
            print_usage
            return
            ;;
        --continue)
            is_merging || fail "there is no merge to continue."
            require_development_environment
            ;;
        -*)
            print_usage >&2
            exit 2
            ;;
        *)
            is_merging && fail "a merge is in progress. Finish it with --continue or drop it with \`git merge --abort\`."
            require_development_environment
            require_clean_checkout

            print_step "Fetching upstream"
            git fetch upstream --tags
            release=${1:-$(get_latest_release)}
            git rev-parse --quiet --verify "$release^{commit}" >/dev/null || fail "there is no release '$release'."

            if git merge-base --is-ancestor "$release" HEAD; then
                print_step "Already up to date with $release."
                return
            fi

            print_step "Merging $release"
            start_merge "$release"
            ;;
    esac

    take_upstream_generated_files
    require_resolved_conflicts

    print_step "Installing dependencies"
    install_dependencies

    print_step "Regenerating files"
    regenerate_files

    run_checks
    commit_merge
}

main "$@"
