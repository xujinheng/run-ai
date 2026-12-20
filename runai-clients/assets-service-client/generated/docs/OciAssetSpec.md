# OciAssetSpec

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Reference** | Pointer to **NullableString** | OCI image reference. (mandatory) | [optional] 
**Path** | Pointer to **NullableString** | Local path within the workload to which the OCI image will be mapped. (mandatory) | [optional] 
**PullPolicy** | Pointer to [**NullableImagePullPolicy**](ImagePullPolicy.md) |  | [optional] 
**CredentialId** | Pointer to **NullableString** | UUID of a shared docker-registry credential asset required for authenticating with private OCI registries. | [optional] 

## Methods

### NewOciAssetSpec

`func NewOciAssetSpec() *OciAssetSpec`

NewOciAssetSpec instantiates a new OciAssetSpec object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewOciAssetSpecWithDefaults

`func NewOciAssetSpecWithDefaults() *OciAssetSpec`

NewOciAssetSpecWithDefaults instantiates a new OciAssetSpec object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetReference

`func (o *OciAssetSpec) GetReference() string`

GetReference returns the Reference field if non-nil, zero value otherwise.

### GetReferenceOk

`func (o *OciAssetSpec) GetReferenceOk() (*string, bool)`

GetReferenceOk returns a tuple with the Reference field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReference

`func (o *OciAssetSpec) SetReference(v string)`

SetReference sets Reference field to given value.

### HasReference

`func (o *OciAssetSpec) HasReference() bool`

HasReference returns a boolean if a field has been set.

### SetReferenceNil

`func (o *OciAssetSpec) SetReferenceNil(b bool)`

 SetReferenceNil sets the value for Reference to be an explicit nil

### UnsetReference
`func (o *OciAssetSpec) UnsetReference()`

UnsetReference ensures that no value is present for Reference, not even an explicit nil
### GetPath

`func (o *OciAssetSpec) GetPath() string`

GetPath returns the Path field if non-nil, zero value otherwise.

### GetPathOk

`func (o *OciAssetSpec) GetPathOk() (*string, bool)`

GetPathOk returns a tuple with the Path field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPath

`func (o *OciAssetSpec) SetPath(v string)`

SetPath sets Path field to given value.

### HasPath

`func (o *OciAssetSpec) HasPath() bool`

HasPath returns a boolean if a field has been set.

### SetPathNil

`func (o *OciAssetSpec) SetPathNil(b bool)`

 SetPathNil sets the value for Path to be an explicit nil

### UnsetPath
`func (o *OciAssetSpec) UnsetPath()`

UnsetPath ensures that no value is present for Path, not even an explicit nil
### GetPullPolicy

`func (o *OciAssetSpec) GetPullPolicy() ImagePullPolicy`

GetPullPolicy returns the PullPolicy field if non-nil, zero value otherwise.

### GetPullPolicyOk

`func (o *OciAssetSpec) GetPullPolicyOk() (*ImagePullPolicy, bool)`

GetPullPolicyOk returns a tuple with the PullPolicy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPullPolicy

`func (o *OciAssetSpec) SetPullPolicy(v ImagePullPolicy)`

SetPullPolicy sets PullPolicy field to given value.

### HasPullPolicy

`func (o *OciAssetSpec) HasPullPolicy() bool`

HasPullPolicy returns a boolean if a field has been set.

### SetPullPolicyNil

`func (o *OciAssetSpec) SetPullPolicyNil(b bool)`

 SetPullPolicyNil sets the value for PullPolicy to be an explicit nil

### UnsetPullPolicy
`func (o *OciAssetSpec) UnsetPullPolicy()`

UnsetPullPolicy ensures that no value is present for PullPolicy, not even an explicit nil
### GetCredentialId

`func (o *OciAssetSpec) GetCredentialId() string`

GetCredentialId returns the CredentialId field if non-nil, zero value otherwise.

### GetCredentialIdOk

`func (o *OciAssetSpec) GetCredentialIdOk() (*string, bool)`

GetCredentialIdOk returns a tuple with the CredentialId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCredentialId

`func (o *OciAssetSpec) SetCredentialId(v string)`

SetCredentialId sets CredentialId field to given value.

### HasCredentialId

`func (o *OciAssetSpec) HasCredentialId() bool`

HasCredentialId returns a boolean if a field has been set.

### SetCredentialIdNil

`func (o *OciAssetSpec) SetCredentialIdNil(b bool)`

 SetCredentialIdNil sets the value for CredentialId to be an explicit nil

### UnsetCredentialId
`func (o *OciAssetSpec) UnsetCredentialId()`

UnsetCredentialId ensures that no value is present for CredentialId, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


