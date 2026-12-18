# terra_api.model.BankStatementRow

## Load the model package
```dart
import 'package:terra_api/api.dart';
```

## Properties
Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**line** | **int** |  | 
**bookedOn** | [**DateTime**](DateTime.md) |  | 
**amount** | **int** | Minor units, incoming positive. | 
**currency** | **String** |  | 
**variableSymbol** | **String** |  | 
**specificSymbol** | **String** |  | 
**counterpartyName** | **String** |  | 
**counterpartyAccount** | **String** |  | 
**message** | **String** |  | 
**status** | **String** | duplicate: already stored for the account, not stored again. | 
**matchStatus** | **String** | What the matching did with a new transaction; for a duplicate the status of the stored one. | [optional] 
**matchNote** | **String** |  | [optional] 

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


