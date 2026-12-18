//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//
// @dart=2.18

// ignore_for_file: unused_element, unused_import
// ignore_for_file: always_put_required_named_parameters_first
// ignore_for_file: constant_identifier_names
// ignore_for_file: lines_longer_than_80_chars

part of openapi.api;

class BankStatementResult {
  /// Returns a new [BankStatementResult] instance.
  BankStatementResult({
    required this.dryRun,
    required this.stored,
    required this.encoding,
    this.columns = const [],
    required this.mapping,
    required this.total,
    required this.new_,
    required this.duplicates,
    required this.matched,
    required this.suggested,
    required this.unmatched,
    required this.ignored,
    this.errors = const [],
    this.rows = const [],
    required this.rowsTruncated,
  });

  bool dryRun;

  /// The transactions were written (false for a dry run and when the file has errors).
  bool stored;

  /// utf-8, utf-16 or windows-1250 (empty when the file could not be decoded).
  String encoding;

  /// The header row of the file.
  List<String> columns;

  BankStatementMapping mapping;

  /// Transactions in the file.
  int total;

  int new_;

  int duplicates;

  /// New transactions matched automatically.
  int matched;

  /// New transactions with a suggestion for the landlord to confirm.
  int suggested;

  int unmatched;

  /// New outgoing transactions.
  int ignored;

  List<BankStatementError> errors;

  /// The first 200 transactions of the file.
  List<BankStatementRow> rows;

  bool rowsTruncated;

  @override
  bool operator ==(Object other) => identical(this, other) || other is BankStatementResult &&
    other.dryRun == dryRun &&
    other.stored == stored &&
    other.encoding == encoding &&
    _deepEquality.equals(other.columns, columns) &&
    other.mapping == mapping &&
    other.total == total &&
    other.new_ == new_ &&
    other.duplicates == duplicates &&
    other.matched == matched &&
    other.suggested == suggested &&
    other.unmatched == unmatched &&
    other.ignored == ignored &&
    _deepEquality.equals(other.errors, errors) &&
    _deepEquality.equals(other.rows, rows) &&
    other.rowsTruncated == rowsTruncated;

  @override
  int get hashCode =>
    // ignore: unnecessary_parenthesis
    (dryRun.hashCode) +
    (stored.hashCode) +
    (encoding.hashCode) +
    (columns.hashCode) +
    (mapping.hashCode) +
    (total.hashCode) +
    (new_.hashCode) +
    (duplicates.hashCode) +
    (matched.hashCode) +
    (suggested.hashCode) +
    (unmatched.hashCode) +
    (ignored.hashCode) +
    (errors.hashCode) +
    (rows.hashCode) +
    (rowsTruncated.hashCode);

  @override
  String toString() => 'BankStatementResult[dryRun=$dryRun, stored=$stored, encoding=$encoding, columns=$columns, mapping=$mapping, total=$total, new_=$new_, duplicates=$duplicates, matched=$matched, suggested=$suggested, unmatched=$unmatched, ignored=$ignored, errors=$errors, rows=$rows, rowsTruncated=$rowsTruncated]';

  Map<String, dynamic> toJson() {
    final json = <String, dynamic>{};
      json[r'dry_run'] = this.dryRun;
      json[r'stored'] = this.stored;
      json[r'encoding'] = this.encoding;
      json[r'columns'] = this.columns;
      json[r'mapping'] = this.mapping;
      json[r'total'] = this.total;
      json[r'new'] = this.new_;
      json[r'duplicates'] = this.duplicates;
      json[r'matched'] = this.matched;
      json[r'suggested'] = this.suggested;
      json[r'unmatched'] = this.unmatched;
      json[r'ignored'] = this.ignored;
      json[r'errors'] = this.errors;
      json[r'rows'] = this.rows;
      json[r'rows_truncated'] = this.rowsTruncated;
    return json;
  }

  /// Returns a new [BankStatementResult] instance and imports its values from
  /// [value] if it's a [Map], null otherwise.
  // ignore: prefer_constructors_over_static_methods
  static BankStatementResult? fromJson(dynamic value) {
    if (value is Map) {
      final json = value.cast<String, dynamic>();

      // Ensure that the map contains the required keys.
      // Note 1: the values aren't checked for validity beyond being non-null.
      // Note 2: this code is stripped in release mode!
      assert(() {
        requiredKeys.forEach((key) {
          assert(json.containsKey(key), 'Required key "BankStatementResult[$key]" is missing from JSON.');
          assert(json[key] != null, 'Required key "BankStatementResult[$key]" has a null value in JSON.');
        });
        return true;
      }());

      return BankStatementResult(
        dryRun: mapValueOfType<bool>(json, r'dry_run')!,
        stored: mapValueOfType<bool>(json, r'stored')!,
        encoding: mapValueOfType<String>(json, r'encoding')!,
        columns: json[r'columns'] is Iterable
            ? (json[r'columns'] as Iterable).cast<String>().toList(growable: false)
            : const [],
        mapping: BankStatementMapping.fromJson(json[r'mapping'])!,
        total: mapValueOfType<int>(json, r'total')!,
        new_: mapValueOfType<int>(json, r'new')!,
        duplicates: mapValueOfType<int>(json, r'duplicates')!,
        matched: mapValueOfType<int>(json, r'matched')!,
        suggested: mapValueOfType<int>(json, r'suggested')!,
        unmatched: mapValueOfType<int>(json, r'unmatched')!,
        ignored: mapValueOfType<int>(json, r'ignored')!,
        errors: BankStatementError.listFromJson(json[r'errors']),
        rows: BankStatementRow.listFromJson(json[r'rows']),
        rowsTruncated: mapValueOfType<bool>(json, r'rows_truncated')!,
      );
    }
    return null;
  }

  static List<BankStatementResult> listFromJson(dynamic json, {bool growable = false,}) {
    final result = <BankStatementResult>[];
    if (json is List && json.isNotEmpty) {
      for (final row in json) {
        final value = BankStatementResult.fromJson(row);
        if (value != null) {
          result.add(value);
        }
      }
    }
    return result.toList(growable: growable);
  }

  static Map<String, BankStatementResult> mapFromJson(dynamic json) {
    final map = <String, BankStatementResult>{};
    if (json is Map && json.isNotEmpty) {
      json = json.cast<String, dynamic>(); // ignore: parameter_assignments
      for (final entry in json.entries) {
        final value = BankStatementResult.fromJson(entry.value);
        if (value != null) {
          map[entry.key] = value;
        }
      }
    }
    return map;
  }

  // maps a json object with a list of BankStatementResult-objects as value to a dart map
  static Map<String, List<BankStatementResult>> mapListFromJson(dynamic json, {bool growable = false,}) {
    final map = <String, List<BankStatementResult>>{};
    if (json is Map && json.isNotEmpty) {
      // ignore: parameter_assignments
      json = json.cast<String, dynamic>();
      for (final entry in json.entries) {
        map[entry.key] = BankStatementResult.listFromJson(entry.value, growable: growable,);
      }
    }
    return map;
  }

  /// The list of required keys that must be present in a JSON.
  static const requiredKeys = <String>{
    'dry_run',
    'stored',
    'encoding',
    'columns',
    'mapping',
    'total',
    'new',
    'duplicates',
    'matched',
    'suggested',
    'unmatched',
    'ignored',
    'errors',
    'rows',
    'rows_truncated',
  };
}

