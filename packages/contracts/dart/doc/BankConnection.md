# terra_api.model.BankConnection

## Load the model package
```dart
import 'package:terra_api/api.dart';
```

## Properties
Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **String** |  | 
**provider** | **String** | file: an account added by IBAN and fed by statement files only. | 
**status** | **String** |  | 
**iban** | **String** |  | 
**lastSyncedAt** | [**DateTime**](DateTime.md) | The last sync or statement import. | [optional] 
**importMapping** | [**BankStatementMapping**](BankStatementMapping.md) |  | [optional] 
**createdAt** | [**DateTime**](DateTime.md) |  | 

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


