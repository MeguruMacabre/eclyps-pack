#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
version="${ECLYPS_VERSION:-0.4.2}"
[[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || { echo "Use X.Y.Z version"; exit 1; }
target="${1:-native}"
hostos="$(go env GOHOSTOS)"
hostarch="$(go env GOHOSTARCH)"
if [[ "$target" == native ]]; then target="$hostos-$hostarch"; fi
if [[ "$target" == all ]]; then
  "$0" windows-amd64
  "$0" windows-arm64
  if [[ "$hostos" != windows ]]; then "$0" "$hostos-$hostarch"; fi
  echo "Other native targets: use the CI matrix or run this script on macOS/Linux."
  exit 0
fi
os="${target%-*}"; arch="${target##*-}"
[[ "$arch" == amd64 || "$arch" == arm64 ]] || exit 1
[[ "$os" == windows || "$os" == darwin || "$os" == linux ]] || exit 1
if [[ "$os" != windows && "$target" != "$hostos-$hostarch" ]]; then echo "Native $target runner required"; exit 1; fi
if [[ -n "${ECLYPS_UPDATE_KEY:-}" ]]; then
  go run ./cmd/release-sign check-key "$ECLYPS_UPDATE_KEY"
fi
out="$(pwd)/release/$target"
mkdir -p "$out"
if [[ "$os" == windows ]]; then
  command -v "${MAKENSIS:-makensis}" >/dev/null || { echo "Install NSIS (brew install makensis / apt install nsis)"; exit 1; }
  go run ./scripts/installer-art "$(pwd)/installers/generated"
  go mod download github.com/wailsapp/wails/v3
  webview="$(go env GOMODCACHE)/github.com/wailsapp/wails/v3@$(go list -m -f '{{.Version}}' github.com/wailsapp/wails/v3)/internal/commands/webview2/MicrosoftEdgeWebview2Setup.exe"
  [[ -f "$webview" ]] || { echo "WebView2 bootstrapper missing"; exit 1; }
fi
for app in launcher host; do
  product="ECLYPS PACK"; [[ "$app" == host ]] && product="ECLYPS HOST"
  id="eclyps-$app"
  (cd "cmd/$app/frontend"; if [[ "${ECLYPS_SKIP_NPM_CI:-0}" != 1 ]]; then npm ci; fi; npm run build; touch dist/.gitkeep)
  bin="$out/$id"
  flags="-s -w -X main.appVersion=$version"
  if [[ "$os" == windows ]]; then
    bin="$bin.exe"
    resource="cmd/$app/wails_windows_${arch}.syso"
    setup_resource="cmd/setup/setup_windows_${arch}.syso"
    trap 'rm -f "$out/.maintenance-$id.exe" "$resource" "$setup_resource" cmd/setup/payload/installer.exe cmd/setup/payload/webview.exe cmd/setup/ui/{cover.png,icon.png,Play-400.ttf,Play-700.ttf}' EXIT
    go run ./scripts/windows-resource "$arch" "cmd/$app/build/windows/icon.ico" "cmd/$app/build/windows/wails.exe.manifest" "cmd/$app/build/windows/info.json" "$resource" "$version" user
    CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build -trimpath -tags production -ldflags="$flags -H windowsgui" -o "$bin" "./cmd/$app"
    installer="$out/$id-$version-$target-setup.exe"
    cp cmd/launcher/frontend/public/design/imgContent.png cmd/setup/ui/cover.png
    cp "cmd/$app/build/appicon.png" cmd/setup/ui/icon.png
    cp cmd/launcher/frontend/public/fonts/Play-{400,700}.ttf cmd/setup/ui/
    go run ./scripts/windows-resource "$arch" "cmd/$app/build/windows/icon.ico" "cmd/$app/build/windows/wails.exe.manifest" "cmd/$app/build/windows/info.json" "$setup_resource" "$version" admin
    maintenance="$out/.maintenance-$id.exe"
    rm -f cmd/setup/payload/{installer,webview}.exe
    CGO_ENABLED=0 GOOS=windows GOARCH="$arch" go build -trimpath -tags production -ldflags="-s -w -H windowsgui -X 'main.product=$product' -X main.appID=$id -X main.appVersion=$version -X main.mode=uninstall" -o "$maintenance" ./cmd/setup
    "${MAKENSIS:-makensis}" "-DPRODUCT=$product" "-DAPPID=$id" "-DVERSION=$version" "-DOUTPUT=$(pwd)/cmd/setup/payload/installer.exe" "-DBINARY=$bin" "-DUNINSTALLER=$maintenance" "-DICON=$(pwd)/cmd/$app/build/windows/icon.ico" "-DLICENSE=$(pwd)/third_party/minecraft-lib-golang/LICENSE" "-DWEBVIEW=$webview" "-DHEADER=$(pwd)/installers/generated/header.bmp" "-DSIDEBAR=$(pwd)/installers/generated/sidebar.bmp" installers/windows.nsi
    cp "$webview" cmd/setup/payload/webview.exe
    rm -f "$maintenance"
    CGO_ENABLED=0 GOOS=windows GOARCH="$arch" go build -trimpath -tags production -ldflags="-s -w -H windowsgui -X 'main.product=$product' -X main.appID=$id -X main.appVersion=$version" -o "$installer" ./cmd/setup
    rm -f "$resource" "$setup_resource" cmd/setup/payload/installer.exe cmd/setup/payload/webview.exe cmd/setup/ui/{cover.png,icon.png,Play-400.ttf,Play-700.ttf}
    trap - EXIT
  elif [[ "$os" == darwin ]]; then
    bundle="$out/$product.app"
    mkdir -p "$bundle/Contents/MacOS" "$bundle/Contents/Resources"
    CGO_ENABLED=1 go build -trimpath -tags production -ldflags="$flags" -o "$bundle/Contents/MacOS/$id" "./cmd/$app"
    cp "cmd/$app/build/darwin/Info.plist" "$bundle/Contents/Info.plist"
    /usr/libexec/PlistBuddy -c "Set :CFBundleExecutable $id" "$bundle/Contents/Info.plist"
    /usr/libexec/PlistBuddy -c "Set :CFBundleShortVersionString $version" "$bundle/Contents/Info.plist"
    /usr/libexec/PlistBuddy -c "Set :CFBundleVersion $version" "$bundle/Contents/Info.plist"
    cp "cmd/$app/build/darwin/icons.icns" "$bundle/Contents/Resources/icons.icns"
    cp third_party/minecraft-lib-golang/LICENSE "$bundle/Contents/Resources/THIRD-PARTY-LICENSE.txt"
    codesign --force --deep --sign "${ECLYPS_MAC_SIGN_ID:--}" "$bundle"
    installer="$out/$id-$version-$target.pkg"
    pkgargs=()
    [[ -z "${ECLYPS_MAC_INSTALLER_ID:-}" ]] || pkgargs+=(--sign "$ECLYPS_MAC_INSTALLER_ID")
    pkgbuild --component "$bundle" --install-location /Applications --version "$version" "${pkgargs[@]}" "$installer"
  else
    command -v dpkg-deb >/dev/null
    root="$(mktemp -d)"
    mkdir -p "$root/DEBIAN" "$root/usr/bin" "$root/usr/share/applications" "$root/usr/share/pixmaps" "$root/usr/share/doc/$id"
    CGO_ENABLED=1 go build -trimpath -tags production -ldflags="$flags" -o "$root/usr/bin/$id" "./cmd/$app"
    printf 'Package: %s\nVersion: %s\nArchitecture: %s\nMaintainer: ECLYPS\nDescription: %s\nDepends: libgtk-4-1, libwebkitgtk-6.0-4\n' "$id" "$version" "$arch" "$product" > "$root/DEBIAN/control"
    printf '[Desktop Entry]\nType=Application\nName=%s\nExec=/usr/bin/%s\nIcon=%s\nCategories=Game;\n' "$product" "$id" "$id" > "$root/usr/share/applications/$id.desktop"
    cp "cmd/$app/build/appicon.png" "$root/usr/share/pixmaps/$id.png"
    cp third_party/minecraft-lib-golang/LICENSE "$root/usr/share/doc/$id/copyright"
    installer="$out/$id-$version-$target.deb"
    dpkg-deb --root-owner-group --build "$root" "$installer"
    rm -rf "$root"
  fi
  if [[ -n "${ECLYPS_UPDATE_KEY:-}" ]]; then
    go run ./cmd/release-sign publish "$ECLYPS_UPDATE_KEY" "$app" "$target" "$version" "$installer" "$(pwd)/updates"
  fi
done
GOOS="$os" GOARCH="$arch" CGO_ENABLED=0 go build -tags nomsgpack -trimpath -ldflags="-s -w" -o "$out/eclyps-repository$([[ "$os" == windows ]] && echo .exe || true)" ./cmd/repository
echo "Installers: $out"
