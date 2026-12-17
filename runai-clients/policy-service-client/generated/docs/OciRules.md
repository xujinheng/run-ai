# OciRules

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Reference** | Pointer to [**NullableStringRules**](StringRules.md) |  | [optional] 
**Path** | Pointer to [**NullableStringRules**](StringRules.md) |  | [optional] 
**PullPolicy** | Pointer to [**NullableImagePullPolicyRules**](ImagePullPolicyRules.md) |  | [optional] 
**ImagePullSecret** | Pointer to [**NullableStringRules**](StringRules.md) |  | [optional] 

## Methods

### NewOciRules

`func NewOciRules() *OciRules`

NewOciRules instantiates a new OciRules object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOciRulesWithDefaults

`func NewOciRulesWithDefaults() *OciRules`

NewOciRulesWithDefaults instantiates a new OciRules object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetReference

`func (o *OciRules) GetReference() StringRules`

GetReference returns the Reference field if non-nil, zero value otherwise.

### GetReferenceOk

`func (o *OciRules) GetReferenceOk() (*StringRules, bool)`

GetReferenceOk returns a tuple with the Reference field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReference

`func (o *OciRules) SetReference(v StringRules)`

SetReference sets Reference field to given value.

### HasReference

`func (o *OciRules) HasReference() bool`

HasReference returns a boolean if a field has been set.

### SetReferenceNil

`func (o *OciRules) SetReferenceNil(b bool)`

 SetReferenceNil sets the value for Reference to be an explicit nil

### UnsetReference
`func (o *OciRules) UnsetReference()`

UnsetReference ensures that no value is present for Reference, not even an explicit nil
### GetPath

`func (o *OciRules) GetPath() StringRules`

GetPath returns the Path field if non-nil, zero value otherwise.

### GetPathOk

`func (o *OciRules) GetPathOk() (*StringRules, bool)`

GetPathOk returns a tuple with the Path field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPath

`func (o *OciRules) SetPath(v StringRules)`

SetPath sets Path field to given value.

### HasPath

`func (o *OciRules) HasPath() bool`

HasPath returns a boolean if a field has been set.

### SetPathNil

`func (o *OciRules) SetPathNil(b bool)`

 SetPathNil sets the value for Path to be an explicit nil

### UnsetPath
`func (o *OciRules) UnsetPath()`

UnsetPath ensures that no value is present for Path, not even an explicit nil
### GetPullPolicy

`func (o *OciRules) GetPullPolicy() ImagePullPolicyRules`

GetPullPolicy returns the PullPolicy field if non-nil, zero value otherwise.

### GetPullPolicyOk

`func (o *OciRules) GetPullPolicyOk() (*ImagePullPolicyRules, bool)`

GetPullPolicyOk returns a tuple with the PullPolicy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPullPolicy

`func (o *OciRules) SetPullPolicy(v ImagePullPolicyRules)`

SetPullPolicy sets PullPolicy field to given value.

### HasPullPolicy

`func (o *OciRules) HasPullPolicy() bool`

HasPullPolicy returns a boolean if a field has been set.

### SetPullPolicyNil

`func (o *OciRules) SetPullPolicyNil(b bool)`

 SetPullPolicyNil sets the value for PullPolicy to be an explicit nil

### UnsetPullPolicy
`func (o *OciRules) UnsetPullPolicy()`

UnsetPullPolicy ensures that no value is present for PullPolicy, not even an explicit nil
### GetImagePullSecret

`func (o *OciRules) GetImagePullSecret() StringRules`

GetImagePullSecret returns the ImagePullSecret field if non-nil, zero value otherwise.

### GetImagePullSecretOk

`func (o *OciRules) GetImagePullSecretOk() (*StringRules, bool)`

GetImagePullSecretOk returns a tuple with the ImagePullSecret field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImagePullSecret

`func (o *OciRules) SetImagePullSecret(v StringRules)`

SetImagePullSecret sets ImagePullSecret field to given value.

### HasImagePullSecret

`func (o *OciRules) HasImagePullSecret() bool`

HasImagePullSecret returns a boolean if a field has been set.

### SetImagePullSecretNil

`func (o *OciRules) SetImagePullSecretNil(b bool)`

 SetImagePullSecretNil sets the value for ImagePullSecret to be an explicit nil

### UnsetImagePullSecret
`func (o *OciRules) UnsetImagePullSecret()`

UnsetImagePullSecret ensures that no value is present for ImagePullSecret, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


