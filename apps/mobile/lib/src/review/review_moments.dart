import 'package:flutter/foundation.dart';
import 'package:ol1n_liveops/ol1n_liveops.dart';
import 'package:shared_preferences/shared_preferences.dart';

/// The review prompt of ol1n_liveops: one set of rules for every ol1n app
/// (active days, core actions, cooldowns, yearly limit). The app only reports
/// what happened; the package decides whether the system dialog is asked for,
/// and the store decides whether it shows. No own star dialog, no "Do you
/// like the app?" question, no button that asks for it.

/// `version` of `pubspec.yaml`; `test/review_prompt_test.dart` keeps them equal.
const kAppVersion = '0.1.0';

/// The numeric App Store id (`apple_id` in StoreMetrics `apps.yaml`); null
/// until the app is on the App Store.
const String? kAppStoreId = null;

/// Whether "Rate the app" has a store page to open: iOS needs the id.
bool get canOpenStorePage => !kIsWeb && (kAppStoreId != null || defaultTargetPlatform == TargetPlatform.android);

/// The review rules' few values in SharedPreferences.
class PrefsLiveOpsStore implements LiveOpsStore {
  PrefsLiveOpsStore(this._prefs);
  final SharedPreferences _prefs;

  @override
  Future<String?> read(String key) async => _prefs.getString(key);

  @override
  Future<void> write(String key, String value) => _prefs.setString(key, value);

  @override
  Future<void> remove(String key) => _prefs.remove(key);
}

/// Starts the rules. Their numbers never leave the phone (no meter) and have no
/// link to the account, the listing or the lease.
Future<void> startReviewPrompt() async {
  if (kIsWeb) return; // no store to rate in
  await Ol1nLiveOps.init(
    LiveOpsConfig(
      app: 'terrareality',
      appVersion: kAppVersion,
      appStoreId: kAppStoreId,
      store: PrefsLiveOpsStore(await SharedPreferences.getInstance()),
    ),
  );
}

/// The user got what they came for ([action]). Call it once the success is
/// visible.
void reviewSuccess(String action) {
  Ol1nLiveOps.coreAction(action);
  Ol1nLiveOps.review.happyMoment(action);
}

/// Something went wrong for the user: no review prompt for a while.
void reviewNegative(String reason) => Ol1nLiveOps.review.negativeSignal(reason);
