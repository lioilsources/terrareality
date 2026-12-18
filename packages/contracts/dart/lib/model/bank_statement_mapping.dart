//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//
// @dart=2.18

// ignore_for_file: unused_element, unused_import
// ignore_for_file: always_put_required_named_parameters_first
// ignore_for_file: constant_identifier_names
// ignore_for_file: lines_longer_than_80_chars

part of openapi.api;

class BankStatementMapping {
  /// Returns a new [BankStatementMapping] instance.
  BankStatementMapping({
    this.date,
    this.amount,
    this.currency,
    this.variableSymbol,
    this.specificSymbol,
    this.constantSymbol,
    this.counterpartyAccount,
    this.counterpartyBankCode,
    this.counterpartyName,
    this.message,
    this.transactionId,
  });

  /// Booking date.
  ///
  /// Please note: This property should have been non-nullable! Since the specification file
  /// does not include a default value (using the "default:" property), however, the generated
  /// source code must fall back to having a nullable type.
  /// Consider adding a "default:" property in the specification file to hide this note.
  ///
  String? date;

  /// Signed amount in major units (incoming positive).
  ///
  /// Please note: This property should have been non-nullable! Since the specification file
  /// does not include a default value (using the "default:" property), however, the generated
  /// source code must fall back to having a nullable type.
  /// Consider adding a "default:" property in the specification file to hide this note.
  ///
  String? amount;

  ///
  /// Please note: This property should have been non-nullable! Since the specification file
  /// does not include a default value (using the "default:" property), however, the generated
  /// source code must fall back to having a nullable type.
  /// Consider adding a "default:" property in the specification file to hide this note.
  ///
  String? currency;

  ///
  /// Please note: This property should have been non-nullable! Since the specification file
  /// does not include a default value (using the "default:" property), however, the generated
  /// source code must fall back to having a nullable type.
  /// Consider adding a "default:" property in the specification file to hide this note.
  ///
  String? variableSymbol;

  ///
  /// Please note: This property should have been non-nullable! Since the specification file
  /// does not include a default value (using the "default:" property), however, the generated
  /// source code must fall back to having a nullable type.
  /// Consider adding a "default:" property in the specification file to hide this note.
  ///
  String? specificSymbol;

  ///
  /// Please note: This property should have been non-nullable! Since the specification file
  /// does not include a default value (using the "default:" property), however, the generated
  /// source code must fall back to having a nullable type.
  /// Consider adding a "default:" property in the specification file to hide this note.
  ///
  String? constantSymbol;

  ///
  /// Please note: This property should have been non-nullable! Since the specification file
  /// does not include a default value (using the "default:" property), however, the generated
  /// source code must fall back to having a nullable type.
  /// Consider adding a "default:" property in the specification file to hide this note.
  ///
  String? counterpartyAccount;

  /// Appended to the counterparty account when the export has it in its own column.
  ///
  /// Please note: This property should have been non-nullable! Since the specification file
  /// does not include a default value (using the "default:" property), however, the generated
  /// source code must fall back to having a nullable type.
  /// Consider adding a "default:" property in the specification file to hide this note.
  ///
  String? counterpartyBankCode;

  ///
  /// Please note: This property should have been non-nullable! Since the specification file
  /// does not include a default value (using the "default:" property), however, the generated
  /// source code must fall back to having a nullable type.
  /// Consider adding a "default:" property in the specification file to hide this note.
  ///
  String? counterpartyName;

  /// Message for the recipient (symbols written only there are found too).
  ///
  /// Please note: This property should have been non-nullable! Since the specification file
  /// does not include a default value (using the "default:" property), however, the generated
  /// source code must fall back to having a nullable type.
  /// Consider adding a "default:" property in the specification file to hide this note.
  ///
  String? message;

  /// The bank's id of the transaction; without it duplicates are recognized by a fingerprint.
  ///
  /// Please note: This property should have been non-nullable! Since the specification file
  /// does not include a default value (using the "default:" property), however, the generated
  /// source code must fall back to having a nullable type.
  /// Consider adding a "default:" property in the specification file to hide this note.
  ///
  String? transactionId;

  @override
  bool operator ==(Object other) => identical(this, other) || other is BankStatementMapping &&
    other.date == date &&
    other.amount == amount &&
    other.currency == currency &&
    other.variableSymbol == variableSymbol &&
    other.specificSymbol == specificSymbol &&
    other.constantSymbol == constantSymbol &&
    other.counterpartyAccount == counterpartyAccount &&
    other.counterpartyBankCode == counterpartyBankCode &&
    other.counterpartyName == counterpartyName &&
    other.message == message &&
    other.transactionId == transactionId;

  @override
  int get hashCode =>
    // ignore: unnecessary_parenthesis
    (date == null ? 0 : date!.hashCode) +
    (amount == null ? 0 : amount!.hashCode) +
    (currency == null ? 0 : currency!.hashCode) +
    (variableSymbol == null ? 0 : variableSymbol!.hashCode) +
    (specificSymbol == null ? 0 : specificSymbol!.hashCode) +
    (constantSymbol == null ? 0 : constantSymbol!.hashCode) +
    (counterpartyAccount == null ? 0 : counterpartyAccount!.hashCode) +
    (counterpartyBankCode == null ? 0 : counterpartyBankCode!.hashCode) +
    (counterpartyName == null ? 0 : counterpartyName!.hashCode) +
    (message == null ? 0 : message!.hashCode) +
    (transactionId == null ? 0 : transactionId!.hashCode);

  @override
  String toString() => 'BankStatementMapping[date=$date, amount=$amount, currency=$currency, variableSymbol=$variableSymbol, specificSymbol=$specificSymbol, constantSymbol=$constantSymbol, counterpartyAccount=$counterpartyAccount, counterpartyBankCode=$counterpartyBankCode, counterpartyName=$counterpartyName, message=$message, transactionId=$transactionId]';

  Map<String, dynamic> toJson() {
    final json = <String, dynamic>{};
    if (this.date != null) {
      json[r'date'] = this.date;
    } else {
      json[r'date'] = null;
    }
    if (this.amount != null) {
      json[r'amount'] = this.amount;
    } else {
      json[r'amount'] = null;
    }
    if (this.currency != null) {
      json[r'currency'] = this.currency;
    } else {
      json[r'currency'] = null;
    }
    if (this.variableSymbol != null) {
      json[r'variable_symbol'] = this.variableSymbol;
    } else {
      json[r'variable_symbol'] = null;
    }
    if (this.specificSymbol != null) {
      json[r'specific_symbol'] = this.specificSymbol;
    } else {
      json[r'specific_symbol'] = null;
    }
    if (this.constantSymbol != null) {
      json[r'constant_symbol'] = this.constantSymbol;
    } else {
      json[r'constant_symbol'] = null;
    }
    if (this.counterpartyAccount != null) {
      json[r'counterparty_account'] = this.counterpartyAccount;
    } else {
      json[r'counterparty_account'] = null;
    }
    if (this.counterpartyBankCode != null) {
      json[r'counterparty_bank_code'] = this.counterpartyBankCode;
    } else {
      json[r'counterparty_bank_code'] = null;
    }
    if (this.counterpartyName != null) {
      json[r'counterparty_name'] = this.counterpartyName;
    } else {
      json[r'counterparty_name'] = null;
    }
    if (this.message != null) {
      json[r'message'] = this.message;
    } else {
      json[r'message'] = null;
    }
    if (this.transactionId != null) {
      json[r'transaction_id'] = this.transactionId;
    } else {
      json[r'transaction_id'] = null;
    }
    return json;
  }

  /// Returns a new [BankStatementMapping] instance and imports its values from
  /// [value] if it's a [Map], null otherwise.
  // ignore: prefer_constructors_over_static_methods
  static BankStatementMapping? fromJson(dynamic value) {
    if (value is Map) {
      final json = value.cast<String, dynamic>();

      // Ensure that the map contains the required keys.
      // Note 1: the values aren't checked for validity beyond being non-null.
      // Note 2: this code is stripped in release mode!
      assert(() {
        requiredKeys.forEach((key) {
          assert(json.containsKey(key), 'Required key "BankStatementMapping[$key]" is missing from JSON.');
          assert(json[key] != null, 'Required key "BankStatementMapping[$key]" has a null value in JSON.');
        });
        return true;
      }());

      return BankStatementMapping(
        date: mapValueOfType<String>(json, r'date'),
        amount: mapValueOfType<String>(json, r'amount'),
        currency: mapValueOfType<String>(json, r'currency'),
        variableSymbol: mapValueOfType<String>(json, r'variable_symbol'),
        specificSymbol: mapValueOfType<String>(json, r'specific_symbol'),
        constantSymbol: mapValueOfType<String>(json, r'constant_symbol'),
        counterpartyAccount: mapValueOfType<String>(json, r'counterparty_account'),
        counterpartyBankCode: mapValueOfType<String>(json, r'counterparty_bank_code'),
        counterpartyName: mapValueOfType<String>(json, r'counterparty_name'),
        message: mapValueOfType<String>(json, r'message'),
        transactionId: mapValueOfType<String>(json, r'transaction_id'),
      );
    }
    return null;
  }

  static List<BankStatementMapping> listFromJson(dynamic json, {bool growable = false,}) {
    final result = <BankStatementMapping>[];
    if (json is List && json.isNotEmpty) {
      for (final row in json) {
        final value = BankStatementMapping.fromJson(row);
        if (value != null) {
          result.add(value);
        }
      }
    }
    return result.toList(growable: growable);
  }

  static Map<String, BankStatementMapping> mapFromJson(dynamic json) {
    final map = <String, BankStatementMapping>{};
    if (json is Map && json.isNotEmpty) {
      json = json.cast<String, dynamic>(); // ignore: parameter_assignments
      for (final entry in json.entries) {
        final value = BankStatementMapping.fromJson(entry.value);
        if (value != null) {
          map[entry.key] = value;
        }
      }
    }
    return map;
  }

  // maps a json object with a list of BankStatementMapping-objects as value to a dart map
  static Map<String, List<BankStatementMapping>> mapListFromJson(dynamic json, {bool growable = false,}) {
    final map = <String, List<BankStatementMapping>>{};
    if (json is Map && json.isNotEmpty) {
      // ignore: parameter_assignments
      json = json.cast<String, dynamic>();
      for (final entry in json.entries) {
        map[entry.key] = BankStatementMapping.listFromJson(entry.value, growable: growable,);
      }
    }
    return map;
  }

  /// The list of required keys that must be present in a JSON.
  static const requiredKeys = <String>{
  };
}

