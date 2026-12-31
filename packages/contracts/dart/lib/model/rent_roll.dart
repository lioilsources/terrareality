//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//
// @dart=2.18

// ignore_for_file: unused_element, unused_import
// ignore_for_file: always_put_required_named_parameters_first
// ignore_for_file: constant_identifier_names
// ignore_for_file: lines_longer_than_80_chars

part of openapi.api;

class RentRoll {
  /// Returns a new [RentRoll] instance.
  RentRoll({
    required this.role,
    this.riskEnabled,
    this.rows = const [],
    this.groups = const [],
    required this.totals,
  });

  Role role;

  /// Always sent. The lease risk score is switched on (feature flag `portfolio.risk`); off: rows carry no `risk_score` and `risk_band`, and the CSV/XLSX columns are empty.
  ///
  /// Please note: This property should have been non-nullable! Since the specification file
  /// does not include a default value (using the "default:" property), however, the generated
  /// source code must fall back to having a nullable type.
  /// Consider adding a "default:" property in the specification file to hide this note.
  ///
  bool? riskEnabled;

  List<RentRollRow> rows;

  List<PortfolioGroup> groups;

  RentRollTotals totals;

  @override
  bool operator ==(Object other) => identical(this, other) || other is RentRoll &&
    other.role == role &&
    other.riskEnabled == riskEnabled &&
    _deepEquality.equals(other.rows, rows) &&
    _deepEquality.equals(other.groups, groups) &&
    other.totals == totals;

  @override
  int get hashCode =>
    // ignore: unnecessary_parenthesis
    (role.hashCode) +
    (riskEnabled == null ? 0 : riskEnabled!.hashCode) +
    (rows.hashCode) +
    (groups.hashCode) +
    (totals.hashCode);

  @override
  String toString() => 'RentRoll[role=$role, riskEnabled=$riskEnabled, rows=$rows, groups=$groups, totals=$totals]';

  Map<String, dynamic> toJson() {
    final json = <String, dynamic>{};
      json[r'role'] = this.role;
    if (this.riskEnabled != null) {
      json[r'risk_enabled'] = this.riskEnabled;
    } else {
      json[r'risk_enabled'] = null;
    }
      json[r'rows'] = this.rows;
      json[r'groups'] = this.groups;
      json[r'totals'] = this.totals;
    return json;
  }

  /// Returns a new [RentRoll] instance and imports its values from
  /// [value] if it's a [Map], null otherwise.
  // ignore: prefer_constructors_over_static_methods
  static RentRoll? fromJson(dynamic value) {
    if (value is Map) {
      final json = value.cast<String, dynamic>();

      // Ensure that the map contains the required keys.
      // Note 1: the values aren't checked for validity beyond being non-null.
      // Note 2: this code is stripped in release mode!
      assert(() {
        requiredKeys.forEach((key) {
          assert(json.containsKey(key), 'Required key "RentRoll[$key]" is missing from JSON.');
          assert(json[key] != null, 'Required key "RentRoll[$key]" has a null value in JSON.');
        });
        return true;
      }());

      return RentRoll(
        role: Role.fromJson(json[r'role'])!,
        riskEnabled: mapValueOfType<bool>(json, r'risk_enabled'),
        rows: RentRollRow.listFromJson(json[r'rows']),
        groups: PortfolioGroup.listFromJson(json[r'groups']),
        totals: RentRollTotals.fromJson(json[r'totals'])!,
      );
    }
    return null;
  }

  static List<RentRoll> listFromJson(dynamic json, {bool growable = false,}) {
    final result = <RentRoll>[];
    if (json is List && json.isNotEmpty) {
      for (final row in json) {
        final value = RentRoll.fromJson(row);
        if (value != null) {
          result.add(value);
        }
      }
    }
    return result.toList(growable: growable);
  }

  static Map<String, RentRoll> mapFromJson(dynamic json) {
    final map = <String, RentRoll>{};
    if (json is Map && json.isNotEmpty) {
      json = json.cast<String, dynamic>(); // ignore: parameter_assignments
      for (final entry in json.entries) {
        final value = RentRoll.fromJson(entry.value);
        if (value != null) {
          map[entry.key] = value;
        }
      }
    }
    return map;
  }

  // maps a json object with a list of RentRoll-objects as value to a dart map
  static Map<String, List<RentRoll>> mapListFromJson(dynamic json, {bool growable = false,}) {
    final map = <String, List<RentRoll>>{};
    if (json is Map && json.isNotEmpty) {
      // ignore: parameter_assignments
      json = json.cast<String, dynamic>();
      for (final entry in json.entries) {
        map[entry.key] = RentRoll.listFromJson(entry.value, growable: growable,);
      }
    }
    return map;
  }

  /// The list of required keys that must be present in a JSON.
  static const requiredKeys = <String>{
    'role',
    'rows',
    'groups',
    'totals',
  };
}

