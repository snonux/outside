# Outside's tasks. `just` lists them.

IMAGE := "localhost/outside:dev"

default:
    @just --list

# Compile the web page's TypeScript into web/dist, which the server embeds.
web:
    tsc -p web

# Build both programs into ./bin.
build: web
    go build -trimpath -o bin/ ./cmd/...

# Everything that needs no phone and no network.
test: web
    gofmt -l . | (! grep .)
    cmp assets/logo.svg web/static/logo.svg
    for f in shared/*.json; do cmp $f outside-android/assets/shared/$(basename $f); done
    go vet ./...
    go test ./...
    node --test web/test/*_test.mjs
    python3 tests/chart_test.py

android-test:
    cd outside-android && flutter analyze && flutter test

# The weather services, made up, and the server that asks them, on this
# machine: http://127.0.0.1:18580, password dev-password.
dev: web
    go run ./internal/fake/cmd -dev 127.0.0.1:18580

# Write the colour themes anew (tool/themes.py) and copy the shared data
# into the Android app.
shared:
    python3 tool/themes.py
    mkdir -p outside-android/assets/shared
    cp shared/*.json outside-android/assets/shared/

# Write the test data the Go and the Dart tests share.
testdata:
    go run ./internal/fake/cmd -at 2026-05-14T08:20:00Z -write testdata
    go test ./internal/weather -update

# Pictures of the terminal and of the web page into docs/images. The web
# ones also walk through the page and fail when something breaks.
shots dir="docs/images":
    mkdir -p {{dir}}
    SHOTS={{absolute_path(dir)}} go test ./internal/tui -run Shots -count=1
    node tool/ansi2png.mjs {{dir}}
    rm -f {{dir}}/*.ansi
    montage {{dir}}/theme-*.png -resize 760x -tile 4x -geometry +8+8 -background '#808080' -colors 256 png8:{{dir}}/themes.png
    rm -f {{dir}}/theme-*.png
    go run ./internal/fake/cmd -at 2026-05-14T08:20:00Z -dev 127.0.0.1:18580 & sleep 5; node tool/shots-web.mjs http://127.0.0.1:18580/ dev-password {{dir}}; s=$?; kill $!; exit $s

# The phone screenshots of the store page, drawn by the app itself.
android-shots:
    cd outside-android && OUTSIDE_SHOTS=fastlane/metadata/android/en-US/images/phoneScreenshots flutter test test/shots_test.dart

# Launcher and store icons from assets/logo.svg.
icons:
    node tool/icons.mjs

# The server's image (context: the repository root).
image:
    podman build --format docker -f image/Dockerfile -t {{IMAGE}} .
