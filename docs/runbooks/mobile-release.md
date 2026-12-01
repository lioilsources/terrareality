# Release mobilní aplikace (TestFlight, Android)

Pipeline je z repa Distribution (`.github/workflows/release-ios.yml`, `release-android.yml`);
spouští ji tag `v*` nebo ruční `workflow_dispatch`. iOS jde do TestFlightu, Android (AAB + APK)
do GitHub Release a do Firebase App Distribution (krok se přeskočí, dokud není
`FIREBASE_ANDROID_APP_ID`). Build bere `API_URL` z proměnné repa `vars.API_URL` (doména zatím není rozhodnutá); Sentry jen se
secretem `SENTRY_DSN_MOBILE`.

Bundle id `com.ol1n.terrareality` (dřív `cz.terrareality.terrareality`, nikdy nevydáno).
Složka v Distribution: `TerraReality`.

## Ruční kroky v účtech

1. **Apple Developer**: App ID `com.ol1n.terrareality` s capability **Push Notifications** a
   **Associated Domains** (entitlements v `apps/mobile/ios/Runner/Runner.entitlements`),
   distribuční profil App Store → `Distribution/Apple/TerraReality/*.mobileprovision`.
2. **App Store Connect**: nová aplikace TerraReality, bundle `com.ol1n.terrareality`,
   SKU `ol1nterrareality`; v TestFlightu interní skupina „Alfa“ s přístupem ke všem buildům.
3. **Google Play** (firemní účet): aplikace `com.ol1n.terrareality`; SHA-256 app signing klíče
   do `ANDROID_CERT_SHA256` pro `assetlinks.json` (`launch.md`, sekce 8).
4. **Firebase** (volitelně): Android aplikace `com.ol1n.terrareality`,
   `google-services.json` → `Distribution/Android/TerraReality/`.
5. **Secrets**: `Distribution/scripts/setup-gh-secrets.sh --repo lioilsources/terrareality --app TerraReality`
   (vygeneruje upload keystore do `Distribution/Android/TerraReality/`); volitelně `SENTRY_DSN_MOBILE`.

## Podpisový tým iOS

Team ID se do veřejného repa necommituje. Lokálně ho drží gitignorovaný
`apps/mobile/ios/Flutter/Team.xcconfig` (`DEVELOPMENT_TEAM = …`), který `Debug.xcconfig` a
`Release.xcconfig` načítají přes `#include?`. CI ho dostává ze secretu `IOS_TEAM_ID`.

Android release v CI: workflow zapíše `android/key.properties` a `android/app/release.keystore`
ze secrets (`storeFile=release.keystore`, relativně k `android/app/`).
