//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//
// @dart=2.18

// ignore_for_file: unused_element, unused_import
// ignore_for_file: always_put_required_named_parameters_first
// ignore_for_file: constant_identifier_names
// ignore_for_file: lines_longer_than_80_chars

part of openapi.api;

class BankStatementInput {
  /// Returns a new [BankStatementInput] instance.
  BankStatementInput({
    required this.content,
    this.filename,
    this.mapping,
    this.saveMapping,
    this.dryRun,
  });

  /// The file, base64 (at most 5 MB).
  String content;

  /// Kept in the audit log.
  ///
  /// Please note: This property should have been non-nullable! Since the specification file
  /// does not include a default value (using the "default:" property), however, the generated
  /// source code must fall back to having a nullable type.
  /// Consider adding a "default:" property in the specification file to hide this note.
  ///
  String? filename;

  ///
  /// Please note: This property should have been non-nullable! Since the specification file
  /// does not include a default value (using the "default:" property), however, the generated
  /// source code must fall back to having a nullable type.
  /// Consider adding a "default:" property in the specification file to hide this note.
  ///
  BankStatementMapping? mapping;

  /// Save the mapping used with the account (always saved when the account has none).
  ///
  /// Please note: This property should have been non-nullable! Since the specification file
  /// does not include a default value (using the "default:" property), however, the generated
  /// source code must fall back to having a nullable type.
  /// Consider adding a "default:" property in the specification file to hide this note.
  ///
  bool? saveMapping;

  /// Preview only; nothing is stored.
  ///
  /// Please note: This property should have been non-nullable! Since the specification file
  /// does not include a default value (using the "default:" property), however, the generated
  /// source code must fall back to having a nullable type.
  /// Consider adding a "default:" property in the specification file to hide this note.
  ///
  bool? dryRun;

  @override
  bool operator ==(Object other) => identical(this, other) || other is BankStatementInput &&
    other.content == content &&
    other.filename == filename &&
    other.mapping == mapping &&
    other.saveMapping == saveMapping &&
    other.dryRun == dryRun;

  @override
  int get hashCode =>
    // ignore: unnecessary_parenthesis
    (content.hashCode) +
    (filename == null ? 0 : filename!.hashCode) +
    (mapping == null ? 0 : mapping!.hashCode) +
    (saveMapping == null ? 0 : saveMapping!.hashCode) +
    (dryRun == null ? 0 : dryRun!.hashCode);

  @override
  String toString() => 'BankStatementInput[content=$content, filename=$filename, mapping=$mapping, saveMapping=$saveMapping, dryRun=$dryRun]';

  Map<String, dynamic> toJson() {
    final json = <String, dynamic>{};
      json[r'content'] = this.content;
    if (this.filename != null) {
      json[r'filename'] = this.filename;
    } else {
      json[r'filename'] = null;
    }
    if (this.mapping != null) {
      json[r'mapping'] = this.mapping;
    } else {
      json[r'mapping'] = null;
    }
    if (this.saveMapping != null) {
      json[r'save_mapping'] = this.saveMapping;
    } else {
      json[r'save_mapping'] = null;
    }
    if (this.dryRun != null) {
      json[r'dry_run'] = this.dryRun;
    } else {
      json[r'dry_run'] = null;
    }
    return json;
  }

  /// Returns a new [BankStatementInput] instance and imports its values from
  /// [value] if it's a [Map], null otherwise.
  // ignore: prefer_constructors_over_static_methods
  static BankStatementInput? fromJson(dynamic value) {
    if (value is Map) {
      final json = value.cast<String, dynamic>();

      // Ensure that the map contains the required keys.
      // Note 1: the values aren't checked for validity beyond being non-null.
      // Note 2: this code is stripped in release mode!
      assert(() {
        requiredKeys.forEach((key) {
          assert(json.containsKey(key), 'Required key "BankStatementInput[$key]" is missing from JSON.');
          assert(json[key] != null, 'Required key "BankStatementInput[$key]" has a null value in JSON.');
        });
        return true;
      }());

      return BankStatementInput(
        content: mapValueOfType<String>(json, r'content')!,
        filename: mapValueOfType<String>(json, r'filename'),
        mapping: BankStatementMapping.fromJson(json[r'mapping']),
        saveMapping: mapValueOfType<bool>(json, r'save_mapping'),
        dryRun: mapValueOfType<bool>(json, r'dry_run'),
      );
    }
    return null;
  }

  static List<BankStatementInput> listFromJson(dynamic json, {bool growable = false,}) {
    final result = <BankStatementInput>[];
    if (json is List && json.isNotEmpty) {
      for (final row in json) {
        final value = BankStatementInput.fromJson(row);
        if (value != null) {
          result.add(value);
        }
      }
    }
    return result.toList(growable: growable);
  }

  static Map<String, BankStatementInput> mapFromJson(dynamic json) {
    final map = <String, BankStatementInput>{};
    if (json is Map && json.isNotEmpty) {
      json = json.cast<String, dynamic>(); // ignore: parameter_assignments
      for (final entry in json.entries) {
        final value = BankStatementInput.fromJson(entry.value);
        if (value != null) {
          map[entry.key] = value;
        }
      }
    }
    return map;
  }

  // maps a json object with a list of BankStatementInput-objects as value to a dart map
  static Map<String, List<BankStatementInput>> mapListFromJson(dynamic json, {bool growable = false,}) {
    final map = <String, List<BankStatementInput>>{};
    if (json is Map && json.isNotEmpty) {
      // ignore: parameter_assignments
      json = json.cast<String, dynamic>();
      for (final entry in json.entries) {
        map[entry.key] = BankStatementInput.listFromJson(entry.value, growable: growable,);
      }
    }
    return map;
  }

  /// The list of required keys that must be present in a JSON.
  static const requiredKeys = <String>{
    'content',
  };
}

