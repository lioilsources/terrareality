//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//
// @dart=2.18

// ignore_for_file: unused_element, unused_import
// ignore_for_file: always_put_required_named_parameters_first
// ignore_for_file: constant_identifier_names
// ignore_for_file: lines_longer_than_80_chars

part of openapi.api;

class BankStatementRow {
  /// Returns a new [BankStatementRow] instance.
  BankStatementRow({
    required this.line,
    required this.bookedOn,
    required this.amount,
    required this.currency,
    required this.variableSymbol,
    required this.specificSymbol,
    required this.counterpartyName,
    required this.counterpartyAccount,
    required this.message,
    required this.status,
    this.matchStatus,
    this.matchNote,
  });

  int line;

  DateTime bookedOn;

  /// Minor units, incoming positive.
  int amount;

  String currency;

  String variableSymbol;

  String specificSymbol;

  String counterpartyName;

  String counterpartyAccount;

  String message;

  /// duplicate: already stored for the account, not stored again.
  BankStatementRowStatusEnum status;

  /// What the matching did with a new transaction; for a duplicate the status of the stored one.
  BankStatementRowMatchStatusEnum? matchStatus;

  ///
  /// Please note: This property should have been non-nullable! Since the specification file
  /// does not include a default value (using the "default:" property), however, the generated
  /// source code must fall back to having a nullable type.
  /// Consider adding a "default:" property in the specification file to hide this note.
  ///
  String? matchNote;

  @override
  bool operator ==(Object other) => identical(this, other) || other is BankStatementRow &&
    other.line == line &&
    other.bookedOn == bookedOn &&
    other.amount == amount &&
    other.currency == currency &&
    other.variableSymbol == variableSymbol &&
    other.specificSymbol == specificSymbol &&
    other.counterpartyName == counterpartyName &&
    other.counterpartyAccount == counterpartyAccount &&
    other.message == message &&
    other.status == status &&
    other.matchStatus == matchStatus &&
    other.matchNote == matchNote;

  @override
  int get hashCode =>
    // ignore: unnecessary_parenthesis
    (line.hashCode) +
    (bookedOn.hashCode) +
    (amount.hashCode) +
    (currency.hashCode) +
    (variableSymbol.hashCode) +
    (specificSymbol.hashCode) +
    (counterpartyName.hashCode) +
    (counterpartyAccount.hashCode) +
    (message.hashCode) +
    (status.hashCode) +
    (matchStatus == null ? 0 : matchStatus!.hashCode) +
    (matchNote == null ? 0 : matchNote!.hashCode);

  @override
  String toString() => 'BankStatementRow[line=$line, bookedOn=$bookedOn, amount=$amount, currency=$currency, variableSymbol=$variableSymbol, specificSymbol=$specificSymbol, counterpartyName=$counterpartyName, counterpartyAccount=$counterpartyAccount, message=$message, status=$status, matchStatus=$matchStatus, matchNote=$matchNote]';

  Map<String, dynamic> toJson() {
    final json = <String, dynamic>{};
      json[r'line'] = this.line;
      json[r'booked_on'] = _dateFormatter.format(this.bookedOn.toUtc());
      json[r'amount'] = this.amount;
      json[r'currency'] = this.currency;
      json[r'variable_symbol'] = this.variableSymbol;
      json[r'specific_symbol'] = this.specificSymbol;
      json[r'counterparty_name'] = this.counterpartyName;
      json[r'counterparty_account'] = this.counterpartyAccount;
      json[r'message'] = this.message;
      json[r'status'] = this.status;
    if (this.matchStatus != null) {
      json[r'match_status'] = this.matchStatus;
    } else {
      json[r'match_status'] = null;
    }
    if (this.matchNote != null) {
      json[r'match_note'] = this.matchNote;
    } else {
      json[r'match_note'] = null;
    }
    return json;
  }

  /// Returns a new [BankStatementRow] instance and imports its values from
  /// [value] if it's a [Map], null otherwise.
  // ignore: prefer_constructors_over_static_methods
  static BankStatementRow? fromJson(dynamic value) {
    if (value is Map) {
      final json = value.cast<String, dynamic>();

      // Ensure that the map contains the required keys.
      // Note 1: the values aren't checked for validity beyond being non-null.
      // Note 2: this code is stripped in release mode!
      assert(() {
        requiredKeys.forEach((key) {
          assert(json.containsKey(key), 'Required key "BankStatementRow[$key]" is missing from JSON.');
          assert(json[key] != null, 'Required key "BankStatementRow[$key]" has a null value in JSON.');
        });
        return true;
      }());

      return BankStatementRow(
        line: mapValueOfType<int>(json, r'line')!,
        bookedOn: mapDateTime(json, r'booked_on', r'')!,
        amount: mapValueOfType<int>(json, r'amount')!,
        currency: mapValueOfType<String>(json, r'currency')!,
        variableSymbol: mapValueOfType<String>(json, r'variable_symbol')!,
        specificSymbol: mapValueOfType<String>(json, r'specific_symbol')!,
        counterpartyName: mapValueOfType<String>(json, r'counterparty_name')!,
        counterpartyAccount: mapValueOfType<String>(json, r'counterparty_account')!,
        message: mapValueOfType<String>(json, r'message')!,
        status: BankStatementRowStatusEnum.fromJson(json[r'status'])!,
        matchStatus: BankStatementRowMatchStatusEnum.fromJson(json[r'match_status']),
        matchNote: mapValueOfType<String>(json, r'match_note'),
      );
    }
    return null;
  }

  static List<BankStatementRow> listFromJson(dynamic json, {bool growable = false,}) {
    final result = <BankStatementRow>[];
    if (json is List && json.isNotEmpty) {
      for (final row in json) {
        final value = BankStatementRow.fromJson(row);
        if (value != null) {
          result.add(value);
        }
      }
    }
    return result.toList(growable: growable);
  }

  static Map<String, BankStatementRow> mapFromJson(dynamic json) {
    final map = <String, BankStatementRow>{};
    if (json is Map && json.isNotEmpty) {
      json = json.cast<String, dynamic>(); // ignore: parameter_assignments
      for (final entry in json.entries) {
        final value = BankStatementRow.fromJson(entry.value);
        if (value != null) {
          map[entry.key] = value;
        }
      }
    }
    return map;
  }

  // maps a json object with a list of BankStatementRow-objects as value to a dart map
  static Map<String, List<BankStatementRow>> mapListFromJson(dynamic json, {bool growable = false,}) {
    final map = <String, List<BankStatementRow>>{};
    if (json is Map && json.isNotEmpty) {
      // ignore: parameter_assignments
      json = json.cast<String, dynamic>();
      for (final entry in json.entries) {
        map[entry.key] = BankStatementRow.listFromJson(entry.value, growable: growable,);
      }
    }
    return map;
  }

  /// The list of required keys that must be present in a JSON.
  static const requiredKeys = <String>{
    'line',
    'booked_on',
    'amount',
    'currency',
    'variable_symbol',
    'specific_symbol',
    'counterparty_name',
    'counterparty_account',
    'message',
    'status',
  };
}

/// duplicate: already stored for the account, not stored again.
class BankStatementRowStatusEnum {
  /// Instantiate a new enum with the provided [value].
  const BankStatementRowStatusEnum._(this.value);

  /// The underlying value of this enum member.
  final String value;

  @override
  String toString() => value;

  String toJson() => value;

  static const new_ = BankStatementRowStatusEnum._(r'new');
  static const duplicate = BankStatementRowStatusEnum._(r'duplicate');

  /// List of all possible values in this [enum][BankStatementRowStatusEnum].
  static const values = <BankStatementRowStatusEnum>[
    new_,
    duplicate,
  ];

  static BankStatementRowStatusEnum? fromJson(dynamic value) => BankStatementRowStatusEnumTypeTransformer().decode(value);

  static List<BankStatementRowStatusEnum> listFromJson(dynamic json, {bool growable = false,}) {
    final result = <BankStatementRowStatusEnum>[];
    if (json is List && json.isNotEmpty) {
      for (final row in json) {
        final value = BankStatementRowStatusEnum.fromJson(row);
        if (value != null) {
          result.add(value);
        }
      }
    }
    return result.toList(growable: growable);
  }
}

/// Transformation class that can [encode] an instance of [BankStatementRowStatusEnum] to String,
/// and [decode] dynamic data back to [BankStatementRowStatusEnum].
class BankStatementRowStatusEnumTypeTransformer {
  factory BankStatementRowStatusEnumTypeTransformer() => _instance ??= const BankStatementRowStatusEnumTypeTransformer._();

  const BankStatementRowStatusEnumTypeTransformer._();

  String encode(BankStatementRowStatusEnum data) => data.value;

  /// Decodes a [dynamic value][data] to a BankStatementRowStatusEnum.
  ///
  /// If [allowNull] is true and the [dynamic value][data] cannot be decoded successfully,
  /// then null is returned. However, if [allowNull] is false and the [dynamic value][data]
  /// cannot be decoded successfully, then an [UnimplementedError] is thrown.
  ///
  /// The [allowNull] is very handy when an API changes and a new enum value is added or removed,
  /// and users are still using an old app with the old code.
  BankStatementRowStatusEnum? decode(dynamic data, {bool allowNull = true}) {
    if (data != null) {
      switch (data) {
        case r'new': return BankStatementRowStatusEnum.new_;
        case r'duplicate': return BankStatementRowStatusEnum.duplicate;
        default:
          if (!allowNull) {
            throw ArgumentError('Unknown enum value to decode: $data');
          }
      }
    }
    return null;
  }

  /// Singleton [BankStatementRowStatusEnumTypeTransformer] instance.
  static BankStatementRowStatusEnumTypeTransformer? _instance;
}


/// What the matching did with a new transaction; for a duplicate the status of the stored one.
class BankStatementRowMatchStatusEnum {
  /// Instantiate a new enum with the provided [value].
  const BankStatementRowMatchStatusEnum._(this.value);

  /// The underlying value of this enum member.
  final String value;

  @override
  String toString() => value;

  String toJson() => value;

  static const unmatched = BankStatementRowMatchStatusEnum._(r'unmatched');
  static const matched = BankStatementRowMatchStatusEnum._(r'matched');
  static const suggested = BankStatementRowMatchStatusEnum._(r'suggested');
  static const ignored = BankStatementRowMatchStatusEnum._(r'ignored');

  /// List of all possible values in this [enum][BankStatementRowMatchStatusEnum].
  static const values = <BankStatementRowMatchStatusEnum>[
    unmatched,
    matched,
    suggested,
    ignored,
  ];

  static BankStatementRowMatchStatusEnum? fromJson(dynamic value) => BankStatementRowMatchStatusEnumTypeTransformer().decode(value);

  static List<BankStatementRowMatchStatusEnum> listFromJson(dynamic json, {bool growable = false,}) {
    final result = <BankStatementRowMatchStatusEnum>[];
    if (json is List && json.isNotEmpty) {
      for (final row in json) {
        final value = BankStatementRowMatchStatusEnum.fromJson(row);
        if (value != null) {
          result.add(value);
        }
      }
    }
    return result.toList(growable: growable);
  }
}

/// Transformation class that can [encode] an instance of [BankStatementRowMatchStatusEnum] to String,
/// and [decode] dynamic data back to [BankStatementRowMatchStatusEnum].
class BankStatementRowMatchStatusEnumTypeTransformer {
  factory BankStatementRowMatchStatusEnumTypeTransformer() => _instance ??= const BankStatementRowMatchStatusEnumTypeTransformer._();

  const BankStatementRowMatchStatusEnumTypeTransformer._();

  String encode(BankStatementRowMatchStatusEnum data) => data.value;

  /// Decodes a [dynamic value][data] to a BankStatementRowMatchStatusEnum.
  ///
  /// If [allowNull] is true and the [dynamic value][data] cannot be decoded successfully,
  /// then null is returned. However, if [allowNull] is false and the [dynamic value][data]
  /// cannot be decoded successfully, then an [UnimplementedError] is thrown.
  ///
  /// The [allowNull] is very handy when an API changes and a new enum value is added or removed,
  /// and users are still using an old app with the old code.
  BankStatementRowMatchStatusEnum? decode(dynamic data, {bool allowNull = true}) {
    if (data != null) {
      switch (data) {
        case r'unmatched': return BankStatementRowMatchStatusEnum.unmatched;
        case r'matched': return BankStatementRowMatchStatusEnum.matched;
        case r'suggested': return BankStatementRowMatchStatusEnum.suggested;
        case r'ignored': return BankStatementRowMatchStatusEnum.ignored;
        default:
          if (!allowNull) {
            throw ArgumentError('Unknown enum value to decode: $data');
          }
      }
    }
    return null;
  }

  /// Singleton [BankStatementRowMatchStatusEnumTypeTransformer] instance.
  static BankStatementRowMatchStatusEnumTypeTransformer? _instance;
}


