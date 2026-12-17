# OcisDefaults

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Attributes** | Pointer to [**NullableOciInstance**](OciInstance.md) |  | [optional] 
**Instances** | Pointer to [**[]OciInstance**](OciInstance.md) | OCI images to mount in the workload. | [optional] 

## Methods

### NewOcisDefaults

`func NewOcisDefaults() *OcisDefaults`

NewOcisDefaults instantiates a new OcisDefaults object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOcisDefaultsWithDefaults

`func NewOcisDefaultsWithDefaults() *OcisDefaults`

NewOcisDefaultsWithDefaults instantiates a new OcisDefaults object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAttributes

`func (o *OcisDefaults) GetAttributes() OciInstance`

GetAttributes returns the Attributes field if non-nil, zero value otherwise.

### GetAttributesOk

`func (o *OcisDefaults) GetAttributesOk() (*OciInstance, bool)`

GetAttributesOk returns a tuple with the Attributes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAttributes

`func (o *OcisDefaults) SetAttributes(v OciInstance)`

SetAttributes sets Attributes field to given value.

### HasAttributes

`func (o *OcisDefaults) HasAttributes() bool`

HasAttributes returns a boolean if a field has been set.

### SetAttributesNil

`func (o *OcisDefaults) SetAttributesNil(b bool)`

 SetAttributesNil sets the value for Attributes to be an explicit nil

### UnsetAttributes
`func (o *OcisDefaults) UnsetAttributes()`

UnsetAttributes ensures that no value is present for Attributes, not even an explicit nil
### GetInstances

`func (o *OcisDefaults) GetInstances() []OciInstance`

GetInstances returns the Instances field if non-nil, zero value otherwise.

### GetInstancesOk

`func (o *OcisDefaults) GetInstancesOk() (*[]OciInstance, bool)`

GetInstancesOk returns a tuple with the Instances field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInstances

`func (o *OcisDefaults) SetInstances(v []OciInstance)`

SetInstances sets Instances field to given value.

### HasInstances

`func (o *OcisDefaults) HasInstances() bool`

HasInstances returns a boolean if a field has been set.

### SetInstancesNil

`func (o *OcisDefaults) SetInstancesNil(b bool)`

 SetInstancesNil sets the value for Instances to be an explicit nil

### UnsetInstances
`func (o *OcisDefaults) UnsetInstances()`

UnsetInstances ensures that no value is present for Instances, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


