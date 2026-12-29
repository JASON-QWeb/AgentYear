#!/bin/bash
# make notarized SIGN_ID="Developer ID Application: …" NOTARY_PROFILE="…"
set -euo pipefail

version=$1
identity=$2
profile=$3
name="AgentYear-$version-universal.dmg"
release="release/v$version"
target="$release/$name"
if [[ -e "$target" ]]; then
  echo "Already exists: $target. Keep published releases intact." >&2
  exit 1
fi
[[ "$(plutil -extract CFBundleShortVersionString raw Info.plist)" == "$version" ]]
mkdir -p build "$release"
work=$(mktemp -d build/notarize.XXXXXXXX)
image="$work/$name"
stage="$work/image"
echo "Building in $work"
make -B dmg SIGN_ID="$identity" DMG="$image" STAGE="$stage"
app="$stage/Agent年度回顾.app"
lipo "$app/Contents/MacOS/AgentYear" -verify_arch arm64 x86_64
for artifact in "$app" "$image"; do
  codesign --verify --strict --all-architectures "$artifact"
  details=$(codesign -dvv "$artifact" 2>&1)
  grep -q '^Authority=Developer ID Application:' <<< "$details"
  grep -q '^Timestamp=' <<< "$details"
done

xcrun notarytool submit "$image" --keychain-profile "$profile" --wait
xcrun stapler staple "$image"
xcrun stapler validate "$image"
spctl --assess --type open --context context:primary-signature "$image"
spctl --assess --type execute "$app"
hdiutil verify -quiet "$image"
mv -n "$image" "$target"
shasum -a 256 "$target"
