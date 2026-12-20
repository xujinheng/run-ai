# OciCommon

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Reference** | Pointer to **NullableString** | OCI image reference. (mandatory) | [optional] 
**Path** | Pointer to **NullableString** | Local path within the workload to which the OCI image will be mapped. (mandatory) | [optional] 
**PullPolicy** | Pointer to [**NullableImagePullPolicy**](ImagePullPolicy.md) |  | [optional] 

## Methods

### NewOciCommon

`func NewOciCommon() *OciCommon`

NewOciCommon instantiates a new OciCommon object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOciCommonWithDefaults

`func NewOciCommonWithDefaults() *OciCommon`

NewOciCommonWithDefaults instantiates a new OciCommon object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetReference

`func (o *OciCommon) GetReference() string`

GetReference returns the Reference field if non-nil, zero value otherwise.

### GetReferenceOk

`func (o *OciCommon) GetReferenceOk() (*string, bool)`

GetReferenceOk returns a tuple with the Reference field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReference

`func (o *OciCommon) SetReference(v string)`

SetReference sets Reference field to given value.

### HasReference

`func (o *OciCommon) HasReference() bool`

HasReference returns a boolean if a field has been set.

### SetReferenceNil

`func (o *OciCommon) SetReferenceNil(b bool)`

 SetReferenceNil sets the value for Reference to be an explicit nil

### UnsetReference
`func (o *OciCommon) UnsetReference()`

UnsetReference ensures that no value is present for Reference, not even an explicit nil
### GetPath

`func (o *OciCommon) GetPath() string`

GetPath returns the Path field if non-nil, zero value otherwise.

### GetPathOk

`func (o *OciCommon) GetPathOk() (*string, bool)`

GetPathOk returns a tuple with the Path field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPath

`func (o *OciCommon) SetPath(v string)`

SetPath sets Path field to given value.

### HasPath

`func (o *OciCommon) HasPath() bool`

HasPath returns a boolean if a field has been set.

### SetPathNil

`func (o *OciCommon) SetPathNil(b bool)`

 SetPathNil sets the value for Path to be an explicit nil

### UnsetPath
`func (o *OciCommon) UnsetPath()`

UnsetPath ensures that no value is present for Path, not even an explicit nil
### GetPullPolicy

`func (o *OciCommon) GetPullPolicy() ImagePullPolicy`

GetPullPolicy returns the PullPolicy field if non-nil, zero value otherwise.

### GetPullPolicyOk

`func (o *OciCommon) GetPullPolicyOk() (*ImagePullPolicy, bool)`

GetPullPolicyOk returns a tuple with the PullPolicy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPullPolicy

`func (o *OciCommon) SetPullPolicy(v ImagePullPolicy)`

SetPullPolicy sets PullPolicy field to given value.

### HasPullPolicy

`func (o *OciCommon) HasPullPolicy() bool`

HasPullPolicy returns a boolean if a field has been set.

### SetPullPolicyNil

`func (o *OciCommon) SetPullPolicyNil(b bool)`

 SetPullPolicyNil sets the value for PullPolicy to be an explicit nil

### UnsetPullPolicy
`func (o *OciCommon) UnsetPullPolicy()`

UnsetPullPolicy ensures that no value is present for PullPolicy, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


