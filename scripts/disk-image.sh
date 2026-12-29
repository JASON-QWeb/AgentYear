#!/bin/bash
set -euo pipefail

stage=$1
image=$2
work=$(mktemp -d "${TMPDIR:-/tmp}/agentyear.XXXXXX")
volume="$work/volume"
mkdir "$volume"
cleanup() {
  if [[ -n "${mounted:-}" ]]; then
    hdiutil detach -quiet "$volume" || return
  fi
  rmdir "$volume"
  rm -f "$work/writable.dmg"
  rmdir "$work"
}
trap cleanup EXIT
# hdiutil does not preserve the source folder's custom-icon bit on the volume root.
hdiutil create -quiet -fs HFS+ -volname 'Agent 年度回顾' -srcfolder "$stage" -format UDRW "$work/writable.dmg"
hdiutil attach -quiet -nobrowse -noautoopen -mountpoint "$volume" "$work/writable.dmg"
mounted=yes
SetFile -a C "$volume"
GetFileInfo -a "$volume" | grep -q C
hdiutil detach -quiet "$volume"
mounted=
hdiutil convert -quiet -ov "$work/writable.dmg" -format UDZO -o "$image"
