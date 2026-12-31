#!/bin/bash
# Run with bash scripts/foundry_test.sh. All release artifacts are local.
set -euo pipefail

installer="$(dirname "$0")/foundry.sh"
root="$(mktemp -d)"
trap 'rm -rf "${root}"' EXIT
export TMPDIR="${root}"
dest="${root}/install dir"
archive="foundry_linux_amd64"
mkdir -p "${dest}" "${root}/bin" "${root}/${archive}/bin"

# Use one release layout on all hosts and serve the requested files locally.
cat >"${root}/bin/uname" <<'EOF'
#!/bin/bash
if [[ ${1:-} == -m ]]; then echo x86_64; else echo Linux; fi
EOF
cat >"${root}/bin/curl" <<'EOF'
#!/bin/bash
set -eu
while [[ $1 != -o ]]; do shift; done
cp "${TMPDIR}/${2##*/}" "$2"
EOF
chmod +x "${root}/bin/"*
export PATH="${root}/bin:${PATH}"

make_release() {
  printf '#!/bin/bash\n%s\n' "$1" >"${root}/${archive}/bin/foundryctl"
  (
    cd "${root}"
    tar -czf "${archive}.tar.gz" "${archive}"
    if command -v sha256sum >/dev/null; then
      sha256sum "${archive}.tar.gz"
    else
      shasum -a 256 "${archive}.tar.gz"
    fi >foundry_2.0.0_checksums.txt
  )
}

upgrade=(bash "${installer}" -y -d "${dest}" -v v2.0.0)

printf '#!/bin/bash\necho "Version: v1.0.0"\n' >"${dest}/foundryctl"
chmod +x "${dest}/foundryctl"

make_release 'echo "broken candidate" >&2; exit 1'
if "${upgrade[@]}" >"${root}/log" 2>&1; then
  echo "Expected the upgrade to fail" >&2
  exit 1
fi
grep -q 'broken candidate' "${root}/log"
"${dest}/foundryctl" version | grep -Fx 'Version: v1.0.0'

make_release 'echo "Version: v2.0.0"'
"${upgrade[@]}"
"${dest}/foundryctl" version | grep -Fx 'Version: v2.0.0'
if compgen -G "${dest}/.foundry-*" >/dev/null; then
  echo "Staging directory left behind" >&2
  exit 1
fi
