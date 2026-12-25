# Publishing Outside on F-Droid

A handoff for the agent (or person) who makes the first release, `0.1.0`,
and gets it into [snonux/fdroid](https://github.com/snonux/fdroid). Later
releases need only [the last section](#later-releases).

## Where it stands

Done:

- The version in the code is `0.1.0+1` (`outside-android/pubspec.yaml`), with
  the store text, icon, screenshots and changelog in
  `outside-android/fastlane/`. Do not bump it for the first release.
- The release workflow is written and waits in
  `ci/workflows/android-release.yml`.
- The app's catalogue entry is
  [fdroid#17](https://github.com/snonux/fdroid/pull/17).
- A release build signed with a throwaway key, made with the commands below,
  works.

Not done, because an agent in the cloud may not do it: writing under
`.github/workflows/`, setting repository secrets, changing the default
branch, and keeping a signing key. So there is no release, no tag and no key
yet.

## What you need

A machine of Paul's where `gh auth status` shows the `snonux` account with
the `repo` and `workflow` scopes (`gh auth refresh -s workflow` adds the
missing one), plus `git`, `keytool` (any JDK) and `openssl`. Flutter is not
needed: GitHub builds the app. The commands work in fish and in bash. Run
them from an up-to-date clone of this repository.

Before you start, look at what exists, and skip what is already done:

```fish
gh repo view snonux/outside --json defaultBranchRef
gh workflow list -R snonux/outside
gh secret list -R snonux/outside
gh release list -R snonux/outside
gh pr view 17 -R snonux/fdroid --json state
ls ~/.config/outside-release ~/.foostore-export
```

## 1. Make main the default branch

GitHub only offers a workflow for a manual run when it is on the default
branch.

```fish
gh repo edit snonux/outside --default-branch main
git switch main && git pull
```

## 2. Put the workflow in place

```fish
mkdir -p .github/workflows
git mv ci/workflows/android-release.yml .github/workflows/
git commit -m "Enable the Android release workflow" && git push
```

## 3. The signing key

The key is the app's identity. If it is lost, or replaced by another one,
nobody can update the installed app. So:

- **If `~/.config/outside-release/release.jks` or a backup of it exists, use
  it. Never make a second one.** The same goes if the secrets are already
  set.
- Never print the key or its password, and never commit them.

Only when there is none:

```fish
mkdir -p -m 700 ~/.config/outside-release
openssl rand -hex 24 > ~/.config/outside-release/password
keytool -genkeypair -noprompt -keystore ~/.config/outside-release/release.jks \
  -storetype PKCS12 -alias outside -keyalg RSA -keysize 4096 -validity 36500 \
  -dname "CN=Outside" -storepass:file ~/.config/outside-release/password \
  -keypass:file ~/.config/outside-release/password
chmod 600 ~/.config/outside-release/*
```

Back it up at once, next to the keys of the other apps:

```fish
mkdir -p ~/.foostore-export
cp -rp ~/.config/outside-release ~/.foostore-export/
```

## 4. The secrets

```fish
base64 -w0 ~/.config/outside-release/release.jks | gh secret set ANDROID_KEYSTORE -R snonux/outside
gh secret set ANDROID_KEY_ALIAS -R snonux/outside --body outside
tr -d '\n' < ~/.config/outside-release/password | gh secret set ANDROID_KEYSTORE_PASSWORD -R snonux/outside
tr -d '\n' < ~/.config/outside-release/password | gh secret set ANDROID_KEY_PASSWORD -R snonux/outside
gh secret list -R snonux/outside
```

The list must show all four. `FDROID_DISPATCH_TOKEN` is optional: with it a
release reaches F-Droid at once instead of within six hours.

## 5. Release

```fish
gh workflow run android-release.yml -R snonux/outside --ref main -f tag=android-v0.1.0
gh run list -R snonux/outside --workflow android-release.yml --limit 1
gh run watch -R snonux/outside
gh release view android-v0.1.0 -R snonux/outside
```

The run creates the tag itself. The release must have three files:
`outside-android-v0.1.0-` with `arm64-v8a`, `armeabi-v7a` and `x86_64`, each
ending in `.apk`.

If the run fails, nothing is lost: fix the cause and start it again with the
same tag. It rebuilds an existing tag and never moves it. A fix in the code
after the tag exists needs a new version instead.

## 6. Publish

Make sure [fdroid#17](https://github.com/snonux/fdroid/pull/17) is merged,
then:

```fish
gh workflow run publish.yml -R snonux/fdroid
gh run watch -R snonux/fdroid
```

Its "Fetch APKs" step must say `downloading` for Outside, not `skipping`.

## 7. Check

```fish
curl -sL https://snonux.github.io/fdroid/repo/index-v2.json | jq -r '.packages["org.buetow.outside"].versions[].manifest | "\(.versionName) \(.versionCode)"'
```

It prints `0.1.0` with `1001`, `2001` and `4001`, one for each file. Then
refresh the repository in the F-Droid app and install Outside.

A phone with the test APK from before this release must uninstall it first,
since that one has another signature. The places and settings on that phone go
with it, unless they are synced with a server.

When all of this is done, delete the sections above from this file, so that
only the next one stays.

## Later releases

1. Raise `version:` in `outside-android/pubspec.yaml`, both the version and
   the number after `+`, which must grow every time.
2. Rewrite `outside-android/fastlane/metadata/android/en-US/changelogs/default.txt`
   (at most 500 characters) and add the change to `CHANGELOG.md`.
3. When it is on `main`, start the workflow as in step 5 with the new tag.
   An agent in the cloud can do this too.

The general rules are in
[releasing-apps.md](https://github.com/snonux/fdroid/blob/main/docs/releasing-apps.md).
