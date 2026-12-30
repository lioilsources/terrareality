//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//
// @dart=2.18

// ignore_for_file: unused_element, unused_import
// ignore_for_file: always_put_required_named_parameters_first
// ignore_for_file: constant_identifier_names
// ignore_for_file: lines_longer_than_80_chars

part of openapi.api;

class BankStatementError {
  /// Returns a new [BankStatementError] instance.
  BankStatementError({
    required this.line,
    required this.code,
    required this.message,
  });

  /// Line of the file (1 = the first line); 0 for the file as a whole.
  int line;

  String code;

  String message;

  @override
  bool operator ==(Object other) => identical(this, other) || other is BankStatementError &&
    other.line == line &&
    other.code == code &&
    other.message == message;

  @override
  int get hashCode =>
    // ignore: unnecessary_parenthesis
    (line.hashCode) +
    (code.hashCode) +
    (message.hashCode);

  @override
  String toString() => 'BankStatementError[line=$line, code=$code, message=$message]';

  Map<String, dynamic> toJson() {
    final json = <String, dynamic>{};
      json[r'line'] = this.line;
      json[r'code'] = this.code;
      json[r'message'] = this.message;
    return json;
  }

  /// Returns a new [BankStatementError] instance and imports its values from
  /// [value] if it's a [Map], null otherwise.
  // ignore: prefer_constructors_over_static_methods
  static BankStatementError? fromJson(dynamic value) {
    if (value is Map) {
      final json = value.cast<String, dynamic>();

      // Ensure that the map contains the required keys.
      // Note 1: the values aren't checked for validity beyond being non-null.
      // Note 2: this code is stripped in release mode!
      assert(() {
        requiredKeys.forEach((key) {
          assert(json.containsKey(key), 'Required key "BankStatementError[$key]" is missing from JSON.');
          assert(json[key] != null, 'Required key "BankStatementError[$key]" has a null value in JSON.');
        });
        return true;
      }());

      return BankStatementError(
        line: mapValueOfType<int>(json, r'line')!,
        code: mapValueOfType<String>(json, r'code')!,
        message: mapValueOfType<String>(json, r'message')!,
      );
    }
    return null;
  }

  static List<BankStatementError> listFromJson(dynamic json, {bool growable = false,}) {
    final result = <BankStatementError>[];
    if (json is List && json.isNotEmpty) {
      for (final row in json) {
        final value = BankStatementError.fromJson(row);
        if (value != null) {
          result.add(value);
        }
      }
    }
    return result.toList(growable: growable);
  }

  static Map<String, BankStatementError> mapFromJson(dynamic json) {
    final map = <String, BankStatementError>{};
    if (json is Map && json.isNotEmpty) {
      json = json.cast<String, dynamic>(); // ignore: parameter_assignments
      for (final entry in json.entries) {
        final value = BankStatementError.fromJson(entry.value);
        if (value != null) {
          map[entry.key] = value;
        }
      }
    }
    return map;
  }

  // maps a json object with a list of BankStatementError-objects as value to a dart map
  static Map<String, List<BankStatementError>> mapListFromJson(dynamic json, {bool growable = false,}) {
    final map = <String, List<BankStatementError>>{};
    if (json is Map && json.isNotEmpty) {
      // ignore: parameter_assignments
      json = json.cast<String, dynamic>();
      for (final entry in json.entries) {
        map[entry.key] = BankStatementError.listFromJson(entry.value, growable: growable,);
      }
    }
    return map;
  }

  /// The list of required keys that must be present in a JSON.
  static const requiredKeys = <String>{
    'line',
    'code',
    'message',
  };
}

