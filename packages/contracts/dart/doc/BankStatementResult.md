# terra_api.model.BankStatementResult

## Load the model package
```dart
import 'package:terra_api/api.dart';
```

## Properties
Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**dryRun** | **bool** |  | 
**stored** | **bool** | The transactions were written (false for a dry run and when the file has errors). | 
**encoding** | **String** | utf-8, utf-16 or windows-1250 (empty when the file could not be decoded). | 
**columns** | **List<String>** | The header row of the file. | [default to const []]
**mapping** | [**BankStatementMapping**](BankStatementMapping.md) |  | 
**total** | **int** | Transactions in the file. | 
**new_** | **int** |  | 
**duplicates** | **int** |  | 
**matched** | **int** | New transactions matched automatically. | 
**suggested** | **int** | New transactions with a suggestion for the landlord to confirm. | 
**unmatched** | **int** |  | 
**ignored** | **int** | New outgoing transactions. | 
**errors** | [**List<BankStatementError>**](BankStatementError.md) |  | [default to const []]
**rows** | [**List<BankStatementRow>**](BankStatementRow.md) | The first 200 transactions of the file. | [default to const []]
**rowsTruncated** | **bool** |  | 

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


