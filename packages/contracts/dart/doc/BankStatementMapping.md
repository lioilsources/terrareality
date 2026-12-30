# terra_api.model.BankStatementMapping

## Load the model package
```dart
import 'package:terra_api/api.dart';
```

## Properties
Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**date** | **String** | Booking date. | [optional] 
**amount** | **String** | Signed amount in major units (incoming positive). | [optional] 
**currency** | **String** |  | [optional] 
**variableSymbol** | **String** |  | [optional] 
**specificSymbol** | **String** |  | [optional] 
**constantSymbol** | **String** |  | [optional] 
**counterpartyAccount** | **String** |  | [optional] 
**counterpartyBankCode** | **String** | Appended to the counterparty account when the export has it in its own column. | [optional] 
**counterpartyName** | **String** |  | [optional] 
**message** | **String** | Message for the recipient (symbols written only there are found too). | [optional] 
**transactionId** | **String** | The bank's id of the transaction; without it duplicates are recognized by a fingerprint. | [optional] 

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


