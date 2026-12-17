# TrainingPolicyDefaultsV2AllOfStorage

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**ConfigMapVolume** | Pointer to [**NullableConfigMapsDefaults**](ConfigMapsDefaults.md) |  | [optional] 
**DataVolume** | Pointer to [**NullableDataVolumesDefaults**](DataVolumesDefaults.md) |  | [optional] 
**EmptyDirVolume** | Pointer to [**NullableEmptyDirsDefaults**](EmptyDirsDefaults.md) |  | [optional] 
**Git** | Pointer to [**NullableGitsDefaults**](GitsDefaults.md) |  | [optional] 
**HostPath** | Pointer to [**NullableHostPathsDefaults**](HostPathsDefaults.md) |  | [optional] 
**Nfs** | Pointer to [**NullableNfssDefaults**](NfssDefaults.md) |  | [optional] 
**Pvc** | Pointer to [**NullablePvcsDefaults**](PvcsDefaults.md) |  | [optional] 
**S3** | Pointer to [**NullableS3sDefaults**](S3sDefaults.md) |  | [optional] 
**SecretVolume** | Pointer to [**NullableSecretsDefaults**](SecretsDefaults.md) |  | [optional] 

## Methods

### NewTrainingPolicyDefaultsV2AllOfStorage

`func NewTrainingPolicyDefaultsV2AllOfStorage() *TrainingPolicyDefaultsV2AllOfStorage`

NewTrainingPolicyDefaultsV2AllOfStorage instantiates a new TrainingPolicyDefaultsV2AllOfStorage object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTrainingPolicyDefaultsV2AllOfStorageWithDefaults

`func NewTrainingPolicyDefaultsV2AllOfStorageWithDefaults() *TrainingPolicyDefaultsV2AllOfStorage`

NewTrainingPolicyDefaultsV2AllOfStorageWithDefaults instantiates a new TrainingPolicyDefaultsV2AllOfStorage object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetConfigMapVolume

`func (o *TrainingPolicyDefaultsV2AllOfStorage) GetConfigMapVolume() ConfigMapsDefaults`

GetConfigMapVolume returns the ConfigMapVolume field if non-nil, zero value otherwise.

### GetConfigMapVolumeOk

`func (o *TrainingPolicyDefaultsV2AllOfStorage) GetConfigMapVolumeOk() (*ConfigMapsDefaults, bool)`

GetConfigMapVolumeOk returns a tuple with the ConfigMapVolume field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConfigMapVolume

`func (o *TrainingPolicyDefaultsV2AllOfStorage) SetConfigMapVolume(v ConfigMapsDefaults)`

SetConfigMapVolume sets ConfigMapVolume field to given value.

### HasConfigMapVolume

`func (o *TrainingPolicyDefaultsV2AllOfStorage) HasConfigMapVolume() bool`

HasConfigMapVolume returns a boolean if a field has been set.

### SetConfigMapVolumeNil

`func (o *TrainingPolicyDefaultsV2AllOfStorage) SetConfigMapVolumeNil(b bool)`

 SetConfigMapVolumeNil sets the value for ConfigMapVolume to be an explicit nil

### UnsetConfigMapVolume
`func (o *TrainingPolicyDefaultsV2AllOfStorage) UnsetConfigMapVolume()`

UnsetConfigMapVolume ensures that no value is present for ConfigMapVolume, not even an explicit nil
### GetDataVolume

`func (o *TrainingPolicyDefaultsV2AllOfStorage) GetDataVolume() DataVolumesDefaults`

GetDataVolume returns the DataVolume field if non-nil, zero value otherwise.

### GetDataVolumeOk

`func (o *TrainingPolicyDefaultsV2AllOfStorage) GetDataVolumeOk() (*DataVolumesDefaults, bool)`

GetDataVolumeOk returns a tuple with the DataVolume field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDataVolume

`func (o *TrainingPolicyDefaultsV2AllOfStorage) SetDataVolume(v DataVolumesDefaults)`

SetDataVolume sets DataVolume field to given value.

### HasDataVolume

`func (o *TrainingPolicyDefaultsV2AllOfStorage) HasDataVolume() bool`

HasDataVolume returns a boolean if a field has been set.

### SetDataVolumeNil

`func (o *TrainingPolicyDefaultsV2AllOfStorage) SetDataVolumeNil(b bool)`

 SetDataVolumeNil sets the value for DataVolume to be an explicit nil

### UnsetDataVolume
`func (o *TrainingPolicyDefaultsV2AllOfStorage) UnsetDataVolume()`

UnsetDataVolume ensures that no value is present for DataVolume, not even an explicit nil
### GetEmptyDirVolume

`func (o *TrainingPolicyDefaultsV2AllOfStorage) GetEmptyDirVolume() EmptyDirsDefaults`

GetEmptyDirVolume returns the EmptyDirVolume field if non-nil, zero value otherwise.

### GetEmptyDirVolumeOk

`func (o *TrainingPolicyDefaultsV2AllOfStorage) GetEmptyDirVolumeOk() (*EmptyDirsDefaults, bool)`

GetEmptyDirVolumeOk returns a tuple with the EmptyDirVolume field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmptyDirVolume

`func (o *TrainingPolicyDefaultsV2AllOfStorage) SetEmptyDirVolume(v EmptyDirsDefaults)`

SetEmptyDirVolume sets EmptyDirVolume field to given value.

### HasEmptyDirVolume

`func (o *TrainingPolicyDefaultsV2AllOfStorage) HasEmptyDirVolume() bool`

HasEmptyDirVolume returns a boolean if a field has been set.

### SetEmptyDirVolumeNil

`func (o *TrainingPolicyDefaultsV2AllOfStorage) SetEmptyDirVolumeNil(b bool)`

 SetEmptyDirVolumeNil sets the value for EmptyDirVolume to be an explicit nil

### UnsetEmptyDirVolume
`func (o *TrainingPolicyDefaultsV2AllOfStorage) UnsetEmptyDirVolume()`

UnsetEmptyDirVolume ensures that no value is present for EmptyDirVolume, not even an explicit nil
### GetGit

`func (o *TrainingPolicyDefaultsV2AllOfStorage) GetGit() GitsDefaults`

GetGit returns the Git field if non-nil, zero value otherwise.

### GetGitOk

`func (o *TrainingPolicyDefaultsV2AllOfStorage) GetGitOk() (*GitsDefaults, bool)`

GetGitOk returns a tuple with the Git field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGit

`func (o *TrainingPolicyDefaultsV2AllOfStorage) SetGit(v GitsDefaults)`

SetGit sets Git field to given value.

### HasGit

`func (o *TrainingPolicyDefaultsV2AllOfStorage) HasGit() bool`

HasGit returns a boolean if a field has been set.

### SetGitNil

`func (o *TrainingPolicyDefaultsV2AllOfStorage) SetGitNil(b bool)`

 SetGitNil sets the value for Git to be an explicit nil

### UnsetGit
`func (o *TrainingPolicyDefaultsV2AllOfStorage) UnsetGit()`

UnsetGit ensures that no value is present for Git, not even an explicit nil
### GetHostPath

`func (o *TrainingPolicyDefaultsV2AllOfStorage) GetHostPath() HostPathsDefaults`

GetHostPath returns the HostPath field if non-nil, zero value otherwise.

### GetHostPathOk

`func (o *TrainingPolicyDefaultsV2AllOfStorage) GetHostPathOk() (*HostPathsDefaults, bool)`

GetHostPathOk returns a tuple with the HostPath field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHostPath

`func (o *TrainingPolicyDefaultsV2AllOfStorage) SetHostPath(v HostPathsDefaults)`

SetHostPath sets HostPath field to given value.

### HasHostPath

`func (o *TrainingPolicyDefaultsV2AllOfStorage) HasHostPath() bool`

HasHostPath returns a boolean if a field has been set.

### SetHostPathNil

`func (o *TrainingPolicyDefaultsV2AllOfStorage) SetHostPathNil(b bool)`

 SetHostPathNil sets the value for HostPath to be an explicit nil

### UnsetHostPath
`func (o *TrainingPolicyDefaultsV2AllOfStorage) UnsetHostPath()`

UnsetHostPath ensures that no value is present for HostPath, not even an explicit nil
### GetNfs

`func (o *TrainingPolicyDefaultsV2AllOfStorage) GetNfs() NfssDefaults`

GetNfs returns the Nfs field if non-nil, zero value otherwise.

### GetNfsOk

`func (o *TrainingPolicyDefaultsV2AllOfStorage) GetNfsOk() (*NfssDefaults, bool)`

GetNfsOk returns a tuple with the Nfs field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNfs

`func (o *TrainingPolicyDefaultsV2AllOfStorage) SetNfs(v NfssDefaults)`

SetNfs sets Nfs field to given value.

### HasNfs

`func (o *TrainingPolicyDefaultsV2AllOfStorage) HasNfs() bool`

HasNfs returns a boolean if a field has been set.

### SetNfsNil

`func (o *TrainingPolicyDefaultsV2AllOfStorage) SetNfsNil(b bool)`

 SetNfsNil sets the value for Nfs to be an explicit nil

### UnsetNfs
`func (o *TrainingPolicyDefaultsV2AllOfStorage) UnsetNfs()`

UnsetNfs ensures that no value is present for Nfs, not even an explicit nil
### GetPvc

`func (o *TrainingPolicyDefaultsV2AllOfStorage) GetPvc() PvcsDefaults`

GetPvc returns the Pvc field if non-nil, zero value otherwise.

### GetPvcOk

`func (o *TrainingPolicyDefaultsV2AllOfStorage) GetPvcOk() (*PvcsDefaults, bool)`

GetPvcOk returns a tuple with the Pvc field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPvc

`func (o *TrainingPolicyDefaultsV2AllOfStorage) SetPvc(v PvcsDefaults)`

SetPvc sets Pvc field to given value.

### HasPvc

`func (o *TrainingPolicyDefaultsV2AllOfStorage) HasPvc() bool`

HasPvc returns a boolean if a field has been set.

### SetPvcNil

`func (o *TrainingPolicyDefaultsV2AllOfStorage) SetPvcNil(b bool)`

 SetPvcNil sets the value for Pvc to be an explicit nil

### UnsetPvc
`func (o *TrainingPolicyDefaultsV2AllOfStorage) UnsetPvc()`

UnsetPvc ensures that no value is present for Pvc, not even an explicit nil
### GetS3

`func (o *TrainingPolicyDefaultsV2AllOfStorage) GetS3() S3sDefaults`

GetS3 returns the S3 field if non-nil, zero value otherwise.

### GetS3Ok

`func (o *TrainingPolicyDefaultsV2AllOfStorage) GetS3Ok() (*S3sDefaults, bool)`

GetS3Ok returns a tuple with the S3 field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetS3

`func (o *TrainingPolicyDefaultsV2AllOfStorage) SetS3(v S3sDefaults)`

SetS3 sets S3 field to given value.

### HasS3

`func (o *TrainingPolicyDefaultsV2AllOfStorage) HasS3() bool`

HasS3 returns a boolean if a field has been set.

### SetS3Nil

`func (o *TrainingPolicyDefaultsV2AllOfStorage) SetS3Nil(b bool)`

 SetS3Nil sets the value for S3 to be an explicit nil

### UnsetS3
`func (o *TrainingPolicyDefaultsV2AllOfStorage) UnsetS3()`

UnsetS3 ensures that no value is present for S3, not even an explicit nil
### GetSecretVolume

`func (o *TrainingPolicyDefaultsV2AllOfStorage) GetSecretVolume() SecretsDefaults`

GetSecretVolume returns the SecretVolume field if non-nil, zero value otherwise.

### GetSecretVolumeOk

`func (o *TrainingPolicyDefaultsV2AllOfStorage) GetSecretVolumeOk() (*SecretsDefaults, bool)`

GetSecretVolumeOk returns a tuple with the SecretVolume field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSecretVolume

`func (o *TrainingPolicyDefaultsV2AllOfStorage) SetSecretVolume(v SecretsDefaults)`

SetSecretVolume sets SecretVolume field to given value.

### HasSecretVolume

`func (o *TrainingPolicyDefaultsV2AllOfStorage) HasSecretVolume() bool`

HasSecretVolume returns a boolean if a field has been set.

### SetSecretVolumeNil

`func (o *TrainingPolicyDefaultsV2AllOfStorage) SetSecretVolumeNil(b bool)`

 SetSecretVolumeNil sets the value for SecretVolume to be an explicit nil

### UnsetSecretVolume
`func (o *TrainingPolicyDefaultsV2AllOfStorage) UnsetSecretVolume()`

UnsetSecretVolume ensures that no value is present for SecretVolume, not even an explicit nil

[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


