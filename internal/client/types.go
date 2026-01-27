// Copyright 2025 The Garage Provider Authors
// SPDX-License-Identifier: MPL-2.0

package client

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
