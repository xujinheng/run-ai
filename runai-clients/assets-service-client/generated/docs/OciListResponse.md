# OciListResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Entries** | [**[]OciAsset**](OciAsset.md) |  | 

## Methods

### NewOciListResponse

`func NewOciListResponse(entries []OciAsset, ) *OciListResponse`

NewOciListResponse instantiates a new OciListResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOciListResponseWithDefaults

`func NewOciListResponseWithDefaults() *OciListResponse`

NewOciListResponseWithDefaults instantiates a new OciListResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetEntries

`func (o *OciListResponse) GetEntries() []OciAsset`

GetEntries returns the Entries field if non-nil, zero value otherwise.

### GetEntriesOk

`func (o *OciListResponse) GetEntriesOk() (*[]OciAsset, bool)`

GetEntriesOk returns a tuple with the Entries field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEntries

`func (o *OciListResponse) SetEntries(v []OciAsset)`

SetEntries sets Entries field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


