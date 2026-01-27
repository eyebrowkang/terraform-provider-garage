// Copyright 2025 The Garage Provider Authors
// SPDX-License-Identifier: MPL-2.0

package client

import "encoding/json"

// KeyPerm represents permissions on the access key (cluster-level).
type KeyPerm struct {
	CreateBucket bool `json:"createBucket"`
}

// BucketKeyPerm represents permissions for a key on a bucket.
type BucketKeyPerm struct {
	Owner *bool `json:"owner,omitempty"`
	Read  *bool `json:"read,omitempty"`
	Write *bool `json:"write,omitempty"`
}

// KeyInfoBucket represents bucket permissions listed in a key response.
type KeyInfoBucket struct {
	ID           string        `json:"id"`
	GlobalAlias  []string      `json:"globalAliases"`
	LocalAliases []string      `json:"localAliases"`
	Permissions  BucketKeyPerm `json:"permissions"`
}

// KeyInfo is the API response for an access key.
type KeyInfo struct {
	AccessKeyID     string          `json:"accessKeyId"`
	Name            string          `json:"name"`
	Created         *string         `json:"created"`
	Expiration      *string         `json:"expiration"`
	Expired         bool            `json:"expired"`
	Permissions     KeyPerm         `json:"permissions"`
	SecretAccessKey *string         `json:"secretAccessKey"`
	Buckets         []KeyInfoBucket `json:"buckets"`
}

// BucketQuotas describes quota limits.
type BucketQuotas struct {
	MaxSize    *int64 `json:"maxSize"`
	MaxObjects *int64 `json:"maxObjects"`
}

// BucketWebsiteConfig describes website config.
type BucketWebsiteConfig struct {
	IndexDocument *string `json:"indexDocument"`
	ErrorDocument *string `json:"errorDocument"`
}

// BucketKeyInfo describes key permissions on a bucket.
type BucketKeyInfo struct {
	AccessKeyID        string        `json:"accessKeyId"`
	Name               string        `json:"name"`
	Permissions        BucketKeyPerm `json:"permissions"`
	BucketLocalAliases []string      `json:"bucketLocalAliases"`
}

// CreateKeyRequest is the request body for CreateKey.
type CreateKeyRequest struct {
	Name         string   `json:"name,omitempty"`
	Expiration   string   `json:"expiration,omitempty"`
	NeverExpires bool     `json:"neverExpires,omitempty"`
	Allow        *KeyPerm `json:"allow,omitempty"`
	Deny         *KeyPerm `json:"deny,omitempty"`
}

// UpdateKeyRequest is the request body for UpdateKey.
type UpdateKeyRequest struct {
	Name         json.RawMessage `json:"name,omitempty"`
	Expiration   json.RawMessage `json:"expiration,omitempty"`
	NeverExpires *bool           `json:"neverExpires,omitempty"`
	Allow        *KeyPerm        `json:"allow,omitempty"`
	Deny         *KeyPerm        `json:"deny,omitempty"`
}

// CreateBucketRequest is the request body for CreateBucket.
type CreateBucketRequest struct {
	GlobalAlias string                  `json:"globalAlias,omitempty"`
	LocalAlias  *CreateBucketLocalAlias `json:"localAlias,omitempty"`
}

// CreateBucketLocalAlias describes a local alias for bucket creation.
type CreateBucketLocalAlias struct {
	AccessKeyID string         `json:"accessKeyId"`
	Alias       string         `json:"alias"`
	Allow       *BucketKeyPerm `json:"allow,omitempty"`
}

// UpdateBucketRequest is the request body for UpdateBucket.
type UpdateBucketRequest struct {
	Quotas        *UpdateBucketQuotas  `json:"quotas,omitempty"`
	WebsiteAccess *UpdateBucketWebsite `json:"websiteAccess,omitempty"`
}

// UpdateBucketQuotas describes quota updates.
type UpdateBucketQuotas struct {
	MaxSize    *int64 `json:"maxSize"`
	MaxObjects *int64 `json:"maxObjects"`
}

// UpdateBucketWebsite describes website access updates.
type UpdateBucketWebsite struct {
	Enabled       bool    `json:"enabled"`
	IndexDocument *string `json:"indexDocument,omitempty"`
	ErrorDocument *string `json:"errorDocument,omitempty"`
}

// BucketAliasGlobalRequest is the request body for global alias operations.
type BucketAliasGlobalRequest struct {
	BucketID    string `json:"bucketId"`
	GlobalAlias string `json:"globalAlias"`
}

// BucketAliasLocalRequest is the request body for local alias operations.
type BucketAliasLocalRequest struct {
	BucketID    string `json:"bucketId"`
	AccessKeyID string `json:"accessKeyId"`
	LocalAlias  string `json:"localAlias"`
}

// BucketKeyPermRequest is the request body for AllowBucketKey / DenyBucketKey.
type BucketKeyPermRequest struct {
	BucketID    string        `json:"bucketId"`
	AccessKeyID string        `json:"accessKeyId"`
	Permissions BucketKeyPerm `json:"permissions"`
}

// BucketInfo is the API response for a bucket.
type BucketInfo struct {
	ID                             string               `json:"id"`
	Created                        string               `json:"created"`
	GlobalAliases                  []string             `json:"globalAliases"`
	WebsiteAccess                  bool                 `json:"websiteAccess"`
	WebsiteConfig                  *BucketWebsiteConfig `json:"websiteConfig"`
	Keys                           []BucketKeyInfo      `json:"keys"`
	Objects                        int64                `json:"objects"`
	Bytes                          int64                `json:"bytes"`
	UnfinishedUploads              int64                `json:"unfinishedUploads"`
	UnfinishedMultipartUploads     int64                `json:"unfinishedMultipartUploads"`
	UnfinishedMultipartUploadParts int64                `json:"unfinishedMultipartUploadParts"`
	UnfinishedMultipartUploadBytes int64                `json:"unfinishedMultipartUploadBytes"`
	Quotas                         BucketQuotas         `json:"quotas"`
}
