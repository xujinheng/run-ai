# OciInstance

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Name** | Pointer to **NullableString** | unique name to identify the instance. primarily used for policy locked rules. | [optional] 
**Reference** | Pointer to **NullableString** | OCI image reference. (mandatory) | [optional] 
**Path** | Pointer to **NullableString** | Local path within the workload to which the OCI image will be mapped. (mandatory) | [optional] 
**PullPolicy** | Pointer to [**NullableImagePullPolicy**](ImagePullPolicy.md) |  | [optional] 
**Exclude** | Pointer to **NullableBool** | Use &#39;true&#39; in case the item is defined in defaults of the policy, and you wish to exclude it from the workload. | [optional] [default to false]
**ImagePullSecret** | Pointer to **NullableString** | Name of the secret containing credentials to pull the OCI image. | [optional] 

## Methods

### NewOciInstance

`func NewOciInstance() *OciInstance`

NewOciInstance instantiates a new OciInstance object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOciInstanceWithDefaults

`func NewOciInstanceWithDefaults() *OciInstance`

NewOciInstanceWithDefaults instantiates a new OciInstance object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetName

`func (o *OciInstance) GetName() string`

GetName returns the Name field if non-nil, zero value otherwise.

### GetNameOk

`func (o *OciInstance) GetNameOk() (*string, bool)`

GetNameOk returns a tuple with the Name field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetName

`func (o *OciInstance) SetName(v string)`

SetName sets Name field to given value.

### HasName

`func (o *OciInstance) HasName() bool`

HasName returns a boolean if a field has been set.

### SetNameNil

`func (o *OciInstance) SetNameNil(b bool)`

 SetNameNil sets the value for Name to be an explicit nil

### UnsetName
`func (o *OciInstance) UnsetName()`

UnsetName ensures that no value is present for Name, not even an explicit nil
### GetReference

`func (o *OciInstance) GetReference() string`

GetReference returns the Reference field if non-nil, zero value otherwise.

### GetReferenceOk

`func (o *OciInstance) GetReferenceOk() (*string, bool)`

GetReferenceOk returns a tuple with the Reference field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReference

`func (o *OciInstance) SetReference(v string)`

SetReference sets Reference field to given value.

### HasReference

`func (o *OciInstance) HasReference() bool`

HasReference returns a boolean if a field has been set.

### SetReferenceNil

`func (o *OciInstance) SetReferenceNil(b bool)`

 SetReferenceNil sets the value for Reference to be an explicit nil

### UnsetReference
`func (o *OciInstance) UnsetReference()`

UnsetReference ensures that no value is present for Reference, not even an explicit nil
### GetPath

`func (o *OciInstance) GetPath() string`

GetPath returns the Path field if non-nil, zero value otherwise.

### GetPathOk

`func (o *OciInstance) GetPathOk() (*string, bool)`

GetPathOk returns a tuple with the Path field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPath

`func (o *OciInstance) SetPath(v string)`

SetPath sets Path field to given value.

### HasPath

`func (o *OciInstance) HasPath() bool`

HasPath returns a boolean if a field has been set.

### SetPathNil

`func (o *OciInstance) SetPathNil(b bool)`

 SetPathNil sets the value for Path to be an explicit nil

### UnsetPath
`func (o *OciInstance) UnsetPath()`

UnsetPath ensures that no value is present for Path, not even an explicit nil
### GetPullPolicy

`func (o *OciInstance) GetPullPolicy() ImagePullPolicy`

GetPullPolicy returns the PullPolicy field if non-nil, zero value otherwise.

### GetPullPolicyOk

`func (o *OciInstance) GetPullPolicyOk() (*ImagePullPolicy, bool)`

GetPullPolicyOk returns a tuple with the PullPolicy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPullPolicy

`func (o *OciInstance) SetPullPolicy(v ImagePullPolicy)`

SetPullPolicy sets PullPolicy field to given value.

### HasPullPolicy

`func (o *OciInstance) HasPullPolicy() bool`

HasPullPolicy returns a boolean if a field has been set.

### SetPullPolicyNil

`func (o *OciInstance) SetPullPolicyNil(b bool)`

 SetPullPolicyNil sets the value for PullPolicy to be an explicit nil

### UnsetPullPolicy
`func (o *OciInstance) UnsetPullPolicy()`

UnsetPullPolicy ensures that no value is present for PullPolicy, not even an explicit nil
### GetExclude

`func (o *OciInstance) GetExclude() bool`

GetExclude returns the Exclude field if non-nil, zero value otherwise.

### GetExcludeOk

`func (o *OciInstance) GetExcludeOk() (*bool, bool)`

GetExcludeOk returns a tuple with the Exclude field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExclude

`func (o *OciInstance) SetExclude(v bool)`

SetExclude sets Exclude field to given value.

### HasExclude

`func (o *OciInstance) HasExclude() bool`

HasExclude returns a boolean if a field has been set.

### SetExcludeNil

`func (o *OciInstance) SetExcludeNil(b bool)`

 SetExcludeNil sets the value for Exclude to be an explicit nil

### UnsetExclude
`func (o *OciInstance) UnsetExclude()`

UnsetExclude ensures that no value is present for Exclude, not even an explicit nil
### GetImagePullSecret

`func (o *OciInstance) GetImagePullSecret() string`

GetImagePullSecret returns the ImagePullSecret field if non-nil, zero value otherwise.

### GetImagePullSecretOk

`func (o *OciInstance) GetImagePullSecretOk() (*string, bool)`

GetImagePullSecretOk returns a tuple with the ImagePullSecret field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetImagePullSecret

`func (o *OciInstance) SetImagePullSecret(v string)`

SetImagePullSecret sets ImagePullSecret field to given value.

### HasImagePullSecret

`func (o *OciInstance) HasImagePullSecret() bool`

HasImagePullSecret returns a boolean if a field has been set.

### SetImagePullSecretNil

`func (o *OciInstance) SetImagePullSecretNil(b bool)`

 SetImagePullSecretNil sets the value for ImagePullSecret to be an explicit nil

### UnsetImagePullSecret
`func (o *OciInstance) UnsetImagePullSecret()`

UnsetImagePullSecret ensures that no value is present for ImagePullSecret, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


