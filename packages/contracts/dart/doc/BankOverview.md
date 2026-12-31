# terra_api.model.BankOverview

## Load the model package
```dart
import 'package:terra_api/api.dart';
```

## Properties
Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**linkingEnabled** | **bool** | Always sent. Linking an account through open banking is available on this instance (`BANK_PROVIDER` is not `off`); off: accounts are added by IBAN and fed by statement files only, and `connectBank` answers 409 `bank_linking_disabled`. | [optional] 
**connections** | [**List<BankConnection>**](BankConnection.md) |  | [default to const []]
**transactions** | [**List<BankTransaction>**](BankTransaction.md) |  | [default to const []]
**transactionsNextBefore** | **String** | Cursor of the next page of transactions (absent on the last page). | [optional] 

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


