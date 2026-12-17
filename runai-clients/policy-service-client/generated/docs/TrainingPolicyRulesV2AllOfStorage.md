# TrainingPolicyRulesV2AllOfStorage

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ConfigMapVolume** | Pointer to [**NullableConfigMapsRules**](ConfigMapsRules.md) |  | [optional] 
**DataVolume** | Pointer to [**NullableDataVolumesRules**](DataVolumesRules.md) |  | [optional] 
**EmptyDirVolume** | Pointer to [**NullableEmptyDirsRules**](EmptyDirsRules.md) |  | [optional] 
**Git** | Pointer to [**NullableGitsRules**](GitsRules.md) |  | [optional] 
**HostPath** | Pointer to [**NullableHostPathsRules**](HostPathsRules.md) |  | [optional] 
**Nfs** | Pointer to [**NullableNfssRules**](NfssRules.md) |  | [optional] 
**Pvc** | Pointer to [**NullablePvcsRules**](PvcsRules.md) |  | [optional] 
**S3** | Pointer to [**NullableS3sRules**](S3sRules.md) |  | [optional] 
**SecretVolume** | Pointer to [**NullableSecretsRules**](SecretsRules.md) |  | [optional] 

## Methods

### NewTrainingPolicyRulesV2AllOfStorage

`func NewTrainingPolicyRulesV2AllOfStorage() *TrainingPolicyRulesV2AllOfStorage`

NewTrainingPolicyRulesV2AllOfStorage instantiates a new TrainingPolicyRulesV2AllOfStorage object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTrainingPolicyRulesV2AllOfStorageWithDefaults

`func NewTrainingPolicyRulesV2AllOfStorageWithDefaults() *TrainingPolicyRulesV2AllOfStorage`

NewTrainingPolicyRulesV2AllOfStorageWithDefaults instantiates a new TrainingPolicyRulesV2AllOfStorage object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetConfigMapVolume

`func (o *TrainingPolicyRulesV2AllOfStorage) GetConfigMapVolume() ConfigMapsRules`

GetConfigMapVolume returns the ConfigMapVolume field if non-nil, zero value otherwise.

### GetConfigMapVolumeOk

`func (o *TrainingPolicyRulesV2AllOfStorage) GetConfigMapVolumeOk() (*ConfigMapsRules, bool)`

GetConfigMapVolumeOk returns a tuple with the ConfigMapVolume field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConfigMapVolume

`func (o *TrainingPolicyRulesV2AllOfStorage) SetConfigMapVolume(v ConfigMapsRules)`

SetConfigMapVolume sets ConfigMapVolume field to given value.

### HasConfigMapVolume

`func (o *TrainingPolicyRulesV2AllOfStorage) HasConfigMapVolume() bool`

HasConfigMapVolume returns a boolean if a field has been set.

### SetConfigMapVolumeNil

`func (o *TrainingPolicyRulesV2AllOfStorage) SetConfigMapVolumeNil(b bool)`

 SetConfigMapVolumeNil sets the value for ConfigMapVolume to be an explicit nil

### UnsetConfigMapVolume
`func (o *TrainingPolicyRulesV2AllOfStorage) UnsetConfigMapVolume()`

UnsetConfigMapVolume ensures that no value is present for ConfigMapVolume, not even an explicit nil
### GetDataVolume

`func (o *TrainingPolicyRulesV2AllOfStorage) GetDataVolume() DataVolumesRules`

GetDataVolume returns the DataVolume field if non-nil, zero value otherwise.

### GetDataVolumeOk

`func (o *TrainingPolicyRulesV2AllOfStorage) GetDataVolumeOk() (*DataVolumesRules, bool)`

GetDataVolumeOk returns a tuple with the DataVolume field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDataVolume

`func (o *TrainingPolicyRulesV2AllOfStorage) SetDataVolume(v DataVolumesRules)`

SetDataVolume sets DataVolume field to given value.

### HasDataVolume

`func (o *TrainingPolicyRulesV2AllOfStorage) HasDataVolume() bool`

HasDataVolume returns a boolean if a field has been set.

### SetDataVolumeNil

`func (o *TrainingPolicyRulesV2AllOfStorage) SetDataVolumeNil(b bool)`

 SetDataVolumeNil sets the value for DataVolume to be an explicit nil

### UnsetDataVolume
`func (o *TrainingPolicyRulesV2AllOfStorage) UnsetDataVolume()`

UnsetDataVolume ensures that no value is present for DataVolume, not even an explicit nil
### GetEmptyDirVolume

`func (o *TrainingPolicyRulesV2AllOfStorage) GetEmptyDirVolume() EmptyDirsRules`

GetEmptyDirVolume returns the EmptyDirVolume field if non-nil, zero value otherwise.

### GetEmptyDirVolumeOk

`func (o *TrainingPolicyRulesV2AllOfStorage) GetEmptyDirVolumeOk() (*EmptyDirsRules, bool)`

GetEmptyDirVolumeOk returns a tuple with the EmptyDirVolume field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmptyDirVolume

`func (o *TrainingPolicyRulesV2AllOfStorage) SetEmptyDirVolume(v EmptyDirsRules)`

SetEmptyDirVolume sets EmptyDirVolume field to given value.

### HasEmptyDirVolume

`func (o *TrainingPolicyRulesV2AllOfStorage) HasEmptyDirVolume() bool`

HasEmptyDirVolume returns a boolean if a field has been set.

### SetEmptyDirVolumeNil

`func (o *TrainingPolicyRulesV2AllOfStorage) SetEmptyDirVolumeNil(b bool)`

 SetEmptyDirVolumeNil sets the value for EmptyDirVolume to be an explicit nil

### UnsetEmptyDirVolume
`func (o *TrainingPolicyRulesV2AllOfStorage) UnsetEmptyDirVolume()`

UnsetEmptyDirVolume ensures that no value is present for EmptyDirVolume, not even an explicit nil
### GetGit

`func (o *TrainingPolicyRulesV2AllOfStorage) GetGit() GitsRules`

GetGit returns the Git field if non-nil, zero value otherwise.

### GetGitOk

`func (o *TrainingPolicyRulesV2AllOfStorage) GetGitOk() (*GitsRules, bool)`

GetGitOk returns a tuple with the Git field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGit

`func (o *TrainingPolicyRulesV2AllOfStorage) SetGit(v GitsRules)`

SetGit sets Git field to given value.

### HasGit

`func (o *TrainingPolicyRulesV2AllOfStorage) HasGit() bool`

HasGit returns a boolean if a field has been set.

### SetGitNil

`func (o *TrainingPolicyRulesV2AllOfStorage) SetGitNil(b bool)`

 SetGitNil sets the value for Git to be an explicit nil

### UnsetGit
`func (o *TrainingPolicyRulesV2AllOfStorage) UnsetGit()`

UnsetGit ensures that no value is present for Git, not even an explicit nil
### GetHostPath

`func (o *TrainingPolicyRulesV2AllOfStorage) GetHostPath() HostPathsRules`

GetHostPath returns the HostPath field if non-nil, zero value otherwise.

### GetHostPathOk

`func (o *TrainingPolicyRulesV2AllOfStorage) GetHostPathOk() (*HostPathsRules, bool)`

GetHostPathOk returns a tuple with the HostPath field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHostPath

`func (o *TrainingPolicyRulesV2AllOfStorage) SetHostPath(v HostPathsRules)`

SetHostPath sets HostPath field to given value.

### HasHostPath

`func (o *TrainingPolicyRulesV2AllOfStorage) HasHostPath() bool`

HasHostPath returns a boolean if a field has been set.

### SetHostPathNil

`func (o *TrainingPolicyRulesV2AllOfStorage) SetHostPathNil(b bool)`

 SetHostPathNil sets the value for HostPath to be an explicit nil

### UnsetHostPath
`func (o *TrainingPolicyRulesV2AllOfStorage) UnsetHostPath()`

UnsetHostPath ensures that no value is present for HostPath, not even an explicit nil
### GetNfs

`func (o *TrainingPolicyRulesV2AllOfStorage) GetNfs() NfssRules`

GetNfs returns the Nfs field if non-nil, zero value otherwise.

### GetNfsOk

`func (o *TrainingPolicyRulesV2AllOfStorage) GetNfsOk() (*NfssRules, bool)`

GetNfsOk returns a tuple with the Nfs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNfs

`func (o *TrainingPolicyRulesV2AllOfStorage) SetNfs(v NfssRules)`

SetNfs sets Nfs field to given value.

### HasNfs

`func (o *TrainingPolicyRulesV2AllOfStorage) HasNfs() bool`

HasNfs returns a boolean if a field has been set.

### SetNfsNil

`func (o *TrainingPolicyRulesV2AllOfStorage) SetNfsNil(b bool)`

 SetNfsNil sets the value for Nfs to be an explicit nil

### UnsetNfs
`func (o *TrainingPolicyRulesV2AllOfStorage) UnsetNfs()`

UnsetNfs ensures that no value is present for Nfs, not even an explicit nil
### GetPvc

`func (o *TrainingPolicyRulesV2AllOfStorage) GetPvc() PvcsRules`

GetPvc returns the Pvc field if non-nil, zero value otherwise.

### GetPvcOk

`func (o *TrainingPolicyRulesV2AllOfStorage) GetPvcOk() (*PvcsRules, bool)`

GetPvcOk returns a tuple with the Pvc field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPvc

`func (o *TrainingPolicyRulesV2AllOfStorage) SetPvc(v PvcsRules)`

SetPvc sets Pvc field to given value.

### HasPvc

`func (o *TrainingPolicyRulesV2AllOfStorage) HasPvc() bool`

HasPvc returns a boolean if a field has been set.

### SetPvcNil

`func (o *TrainingPolicyRulesV2AllOfStorage) SetPvcNil(b bool)`

 SetPvcNil sets the value for Pvc to be an explicit nil

### UnsetPvc
`func (o *TrainingPolicyRulesV2AllOfStorage) UnsetPvc()`

UnsetPvc ensures that no value is present for Pvc, not even an explicit nil
### GetS3

`func (o *TrainingPolicyRulesV2AllOfStorage) GetS3() S3sRules`

GetS3 returns the S3 field if non-nil, zero value otherwise.

### GetS3Ok

`func (o *TrainingPolicyRulesV2AllOfStorage) GetS3Ok() (*S3sRules, bool)`

GetS3Ok returns a tuple with the S3 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetS3

`func (o *TrainingPolicyRulesV2AllOfStorage) SetS3(v S3sRules)`

SetS3 sets S3 field to given value.

### HasS3

`func (o *TrainingPolicyRulesV2AllOfStorage) HasS3() bool`

HasS3 returns a boolean if a field has been set.

### SetS3Nil

`func (o *TrainingPolicyRulesV2AllOfStorage) SetS3Nil(b bool)`

 SetS3Nil sets the value for S3 to be an explicit nil

### UnsetS3
`func (o *TrainingPolicyRulesV2AllOfStorage) UnsetS3()`

UnsetS3 ensures that no value is present for S3, not even an explicit nil
### GetSecretVolume

`func (o *TrainingPolicyRulesV2AllOfStorage) GetSecretVolume() SecretsRules`

GetSecretVolume returns the SecretVolume field if non-nil, zero value otherwise.

### GetSecretVolumeOk

`func (o *TrainingPolicyRulesV2AllOfStorage) GetSecretVolumeOk() (*SecretsRules, bool)`

GetSecretVolumeOk returns a tuple with the SecretVolume field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecretVolume

`func (o *TrainingPolicyRulesV2AllOfStorage) SetSecretVolume(v SecretsRules)`

SetSecretVolume sets SecretVolume field to given value.

### HasSecretVolume

`func (o *TrainingPolicyRulesV2AllOfStorage) HasSecretVolume() bool`

HasSecretVolume returns a boolean if a field has been set.

### SetSecretVolumeNil

`func (o *TrainingPolicyRulesV2AllOfStorage) SetSecretVolumeNil(b bool)`

 SetSecretVolumeNil sets the value for SecretVolume to be an explicit nil

### UnsetSecretVolume
`func (o *TrainingPolicyRulesV2AllOfStorage) UnsetSecretVolume()`

UnsetSecretVolume ensures that no value is present for SecretVolume, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


