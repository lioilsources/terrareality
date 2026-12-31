# terra_api.model.BankStatementInput

## Load the model package
```dart
import 'package:terra_api/api.dart';
```

## Properties
Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**content** | **String** | The file, base64 (at most 5 MB). | 
**filename** | **String** | Kept in the audit log. | [optional] 
**mapping** | [**BankStatementMapping**](BankStatementMapping.md) |  | [optional] 
**saveMapping** | **bool** | Save the mapping used with the account (always saved when the account has none). | [optional] 
**dryRun** | **bool** | Preview only; nothing is stored. | [optional] 

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


