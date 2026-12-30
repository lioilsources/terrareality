# terra_api.model.RentRoll

## Load the model package
```dart
import 'package:terra_api/api.dart';
```

## Properties
Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**role** | [**Role**](Role.md) |  | 
**riskEnabled** | **bool** | Always sent. The lease risk score is switched on (feature flag `portfolio.risk`); off: rows carry no `risk_score` and `risk_band`, and the CSV/XLSX columns are empty. | [optional] 
**rows** | [**List<RentRollRow>**](RentRollRow.md) |  | [default to const []]
**groups** | [**List<PortfolioGroup>**](PortfolioGroup.md) |  | [default to const []]
**totals** | [**RentRollTotals**](RentRollTotals.md) |  | 

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


