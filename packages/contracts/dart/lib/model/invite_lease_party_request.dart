//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//
// @dart=2.18

// ignore_for_file: unused_element, unused_import
// ignore_for_file: always_put_required_named_parameters_first
// ignore_for_file: constant_identifier_names
// ignore_for_file: lines_longer_than_80_chars

part of openapi.api;

class InviteLeasePartyRequest {
  /// Returns a new [InviteLeasePartyRequest] instance.
  InviteLeasePartyRequest({
    this.email,
    this.locale,
  });

  ///
  /// Please note: This property should have been non-nullable! Since the specification file
  /// does not include a default value (using the "default:" property), however, the generated
  /// source code must fall back to having a nullable type.
  /// Consider adding a "default:" property in the specification file to hide this note.
  ///
  String? email;

  ///
  /// Please note: This property should have been non-nullable! Since the specification file
  /// does not include a default value (using the "default:" property), however, the generated
  /// source code must fall back to having a nullable type.
  /// Consider adding a "default:" property in the specification file to hide this note.
  ///
  UserLocale? locale;

  @override
  bool operator ==(Object other) => identical(this, other) || other is InviteLeasePartyRequest &&
    other.email == email &&
    other.locale == locale;

  @override
  int get hashCode =>
    // ignore: unnecessary_parenthesis
    (email == null ? 0 : email!.hashCode) +
    (locale == null ? 0 : locale!.hashCode);

  @override
  String toString() => 'InviteLeasePartyRequest[email=$email, locale=$locale]';

  Map<String, dynamic> toJson() {
    final json = <String, dynamic>{};
    if (this.email != null) {
      json[r'email'] = this.email;
    } else {
      json[r'email'] = null;
    }
    if (this.locale != null) {
      json[r'locale'] = this.locale;
    } else {
      json[r'locale'] = null;
    }
    return json;
  }

  /// Returns a new [InviteLeasePartyRequest] instance and imports its values from
  /// [value] if it's a [Map], null otherwise.
  // ignore: prefer_constructors_over_static_methods
  static InviteLeasePartyRequest? fromJson(dynamic value) {
    if (value is Map) {
      final json = value.cast<String, dynamic>();

      // Ensure that the map contains the required keys.
      // Note 1: the values aren't checked for validity beyond being non-null.
      // Note 2: this code is stripped in release mode!
      assert(() {
        requiredKeys.forEach((key) {
          assert(json.containsKey(key), 'Required key "InviteLeasePartyRequest[$key]" is missing from JSON.');
          assert(json[key] != null, 'Required key "InviteLeasePartyRequest[$key]" has a null value in JSON.');
        });
        return true;
      }());

      return InviteLeasePartyRequest(
        email: mapValueOfType<String>(json, r'email'),
        locale: UserLocale.fromJson(json[r'locale']),
      );
    }
    return null;
  }

  static List<InviteLeasePartyRequest> listFromJson(dynamic json, {bool growable = false,}) {
    final result = <InviteLeasePartyRequest>[];
    if (json is List && json.isNotEmpty) {
      for (final row in json) {
        final value = InviteLeasePartyRequest.fromJson(row);
        if (value != null) {
          result.add(value);
        }
      }
    }
    return result.toList(growable: growable);
  }

  static Map<String, InviteLeasePartyRequest> mapFromJson(dynamic json) {
    final map = <String, InviteLeasePartyRequest>{};
    if (json is Map && json.isNotEmpty) {
      json = json.cast<String, dynamic>(); // ignore: parameter_assignments
      for (final entry in json.entries) {
        final value = InviteLeasePartyRequest.fromJson(entry.value);
        if (value != null) {
          map[entry.key] = value;
        }
      }
    }
    return map;
  }

  // maps a json object with a list of InviteLeasePartyRequest-objects as value to a dart map
  static Map<String, List<InviteLeasePartyRequest>> mapListFromJson(dynamic json, {bool growable = false,}) {
    final map = <String, List<InviteLeasePartyRequest>>{};
    if (json is Map && json.isNotEmpty) {
      // ignore: parameter_assignments
      json = json.cast<String, dynamic>();
      for (final entry in json.entries) {
        map[entry.key] = InviteLeasePartyRequest.listFromJson(entry.value, growable: growable,);
      }
    }
    return map;
  }

  /// The list of required keys that must be present in a JSON.
  static const requiredKeys = <String>{
  };
}

