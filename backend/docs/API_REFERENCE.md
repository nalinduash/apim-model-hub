# API Reference

This document provides comprehensive API reference for the Policy Hub Backend with curl examples for all endpoints.

## Prerequisites

Set environment variables:

```bash
export API_HOST="http://localhost:8080"
export API_KEY="dev-api-key-change-in-production"
```

## Base Response Format

All API responses follow this structure:

**Success Response:**
```json
{
  "data": { ... },
  "meta": {
    "trace_id": "string",
    "timestamp": "2025-12-14T10:00:00Z",
    "request_id": "string"
  }
}
```

**Paginated Response:**
```json
{
  "count": 10,
  "data": [ ... ],
  "pagination": {
    "offset": 0,
    "limit": 20,
    "total": 50
  },
  "meta": {
    "trace_id": "string",
    "timestamp": "2025-12-14T10:00:00Z",
    "request_id": "string"
  }
}
```

**Error Response:**
```json
{
  "code": 400,
  "message": "Error message",
  "description": "Detailed description",
  "moreInfo": "",
  "error": []
}
```

## Health Check

**GET** `/api/v1/internal/health`

Internal health check endpoint.

```bash
curl -X GET "$API_HOST/api/v1/internal/health"
```

**Response (200):**
```json
{
  "data": {
    "status": "ok",
    "timestamp": "2025-12-14T10:00:00Z"
  },
  "meta": {
    "trace_id": "abc123",
    "timestamp": "2025-12-14T10:00:00Z",
    "request_id": "xyz123"
  }
}
```

## Policies

### List Policies

**GET** `/api/v1/policies`

List all policies with optional filtering and pagination.

**Query Parameters:**
- `search` (string): Free text search over name and description
- `category`/`categories` (string): Filter by category (comma-separated)
- `provider`/`providers` (string): Filter by provider (comma-separated)
- `offset` (integer): Number of items to skip (default: 0)
- `limit` (integer): Items to return (default: 20, max: 100)

```bash
# Basic listing
curl -X GET "$API_HOST/api/v1/policies"

# With search and filters
curl -X GET "$API_HOST/api/v1/policies?search=rate&category=security&provider=WSO2&offset=0&limit=10"
```

**Response (200):**
```json
{
  "count": 1,
  "data": [
    {
      "name": "rate-limit",
      "version": "1.1",
      "displayName": "Rate Limiting Policy",
      "description": "Limits API calls per time window",
      "provider": "WSO2",
      "categories": ["security", "traffic-control"],
      "logoUrl": "https://policyhubstorage.blob.core.windows.net/assets/rate-limit/icon.svg",
      "bannerUrl": "https://policyhubstorage.blob.core.windows.net/assets/rate-limit/banner.png",
      "isLatest": true
    }
  ],
  "pagination": {
    "offset": 0,
    "limit": 20,
    "total": 50
  },
  "meta": {
    "trace_id": "abc123",
    "timestamp": "2025-12-14T10:00:00Z",
    "request_id": "xyz123"
  }
}
```

### Get Categories

**GET** `/api/v1/policies/categories`

Get all available categories.

```bash
curl -X GET "$API_HOST/api/v1/policies/categories"
```

**Response (200):**
```json
{
  "data": ["security", "traffic-control", "authentication", "transformation"],
  "meta": {
    "trace_id": "abc123",
    "timestamp": "2025-12-14T10:00:00Z",
    "request_id": "xyz123"
  }
}
```

### Get Providers

**GET** `/api/v1/policies/providers`

Get all available providers.

```bash
curl -X GET "$API_HOST/api/v1/policies/providers"
```

**Response (200):**
```json
{
  "data": ["WSO2", "Community"],
  "meta": {
    "trace_id": "abc123",
    "timestamp": "2025-12-14T10:00:00Z",
    "request_id": "xyz123"
  }
}
```

### Get Policy Summary

**GET** `/api/v1/policies/{name}`

Get policy summary information (latest version).

```bash
curl -X GET "$API_HOST/api/v1/policies/rate-limiting"
```

**Response (200):**
```json
{
  "data": {
    "name": "rate-limit",
    "version": "1.1",
    "displayName": "Rate Limiting Policy",
    "description": "Limits API calls per time window",
    "provider": "WSO2",
    "categories": ["security", "traffic-control"],
    "logoUrl": "https://policyhubstorage.blob.core.windows.net/assets/rate-limit/icon.svg",
    "bannerUrl": "https://policyhubstorage.blob.core.windows.net/assets/rate-limit/banner.png",
    "isLatest": true
  },
  "meta": {
    "trace_id": "abc123",
    "timestamp": "2025-12-14T10:00:00Z",
    "request_id": "xyz123"
  }
}
```

### List Policy Versions

**GET** `/api/v1/policies/{name}/versions`

List all versions of a policy.

```bash
curl -X GET "$API_HOST/api/v1/policies/rate-limiting/versions?offset=0&limit=10"
```

**Response (200):**
```json
{
  "count": 2,
  "data": [
    {
      "name": "rate-limit",
      "version": "1.1",
      "displayName": "Rate Limiting Policy",
      "description": "Limits API calls per time window",
      "provider": "WSO2",
      "categories": ["security", "traffic-control"],
      "logoUrl": "https://policyhubstorage.blob.core.windows.net/assets/rate-limit/icon.svg",
      "bannerUrl": "https://policyhubstorage.blob.core.windows.net/assets/rate-limit/banner.png",
      "isLatest": true
    },
    {
      "name": "rate-limit",
      "version": "1.0",
      "displayName": "Rate Limiting Policy",
      "description": "Limits API calls per time window",
      "provider": "WSO2",
      "categories": ["security", "traffic-control"],
      "logoUrl": "https://policyhubstorage.blob.core.windows.net/assets/rate-limit/icon.svg",
      "bannerUrl": "https://policyhubstorage.blob.core.windows.net/assets/rate-limit/banner.png",
      "isLatest": false
    }
  ],
  "pagination": {
    "offset": 0,
    "limit": 10,
    "total": 2
  },
  "meta": {
    "trace_id": "abc123",
    "timestamp": "2025-12-14T10:00:00Z",
    "request_id": "xyz123"
  }
}
```

### Get Policy Version Detail

**GET** `/api/v1/policies/{name}/versions/{version}`

Get detailed information about a specific policy version.

```bash
curl -X GET "$API_HOST/api/v1/policies/rate-limiting/versions/1.1"
```

**Response (200):**
```json
{
  "data": {
    "name": "rate-limit",
    "version": "1.1",
    "displayName": "Rate Limiting Policy",
    "description": "Limits API calls per time window",
    "provider": "WSO2",
    "categories": ["security", "traffic-control"],
    "logoUrl": "https://policyhubstorage.blob.core.windows.net/assets/rate-limit/icon.svg",
    "bannerUrl": "https://policyhubstorage.blob.core.windows.net/assets/rate-limit/banner.png",
    "isLatest": true
  },
  "meta": {
    "trace_id": "abc123",
    "timestamp": "2025-12-14T10:00:00Z",
    "request_id": "xyz123"
  }
}
```

### Get Policy Definition

**GET** `/api/v1/policies/{name}/versions/{version}/definition`

Get the YAML definition for a policy version.

```bash
curl -X GET "$API_HOST/api/v1/policies/rate-limiting/versions/1.1/definition"
```

**Response (200):**
Returns raw YAML content with `Content-Type: text/yaml`:

```yaml
name: rate-limiting
version: v1.1.0
description: |
  This policy provides the capability to limit the number of API requests per time window.
  It helps prevent API abuse and ensures fair usage across all consumers.

parameters:
  type: object
  properties:
    requestsPerMinute:
      type: integer
      description: Maximum number of requests allowed per minute
      minimum: 1
      maximum: 10000
      default: 100
    burstLimit:
      type: integer
      description: Maximum burst of requests allowed
      minimum: 1
      maximum: 1000
      default: 10
  required:
    - requestsPerMinute
  resolve:
    - requestsPerMinute
    - burstLimit

systemParameters:
  type: object
  properties: {}
```

### Get Documentation Index

**GET** `/api/v1/policies/{name}/versions/{version}/docs`

Get the documentation index for a policy version.

```bash
curl -X GET "$API_HOST/api/v1/policies/rate-limiting/versions/1.1/docs"
```

**Response (200):**
```json
{
  "data": {
    "policy": "rate-limiting",
    "version": "1.1",
    "entry": "overview.md",
    "navigation": [
      {
        "type": "file",
        "title": "Overview", 
        "path": "overview.md"
      },
      {
        "type": "file",
        "title": "Configuration",
        "path": "configuration.md"
      },
      {
        "type": "folder",
        "title": "Examples",
        "path": "examples",
        "children": [
          {
            "type": "file",
            "title": "Basic Example",
            "path": "examples/basic.md"
          }
        ]
      }
    ],
    "storagePath": "https://policyhubstorage.blob.core.windows.net/policies/rate-limiting/1.1/docs/"
  },
  "meta": {
    "trace_id": "abc123",
    "timestamp": "2025-12-14T10:00:00Z",
    "request_id": "xyz123"
  }
}
```

### Batch Resolve Policies

**POST** `/api/v1/policies/resolve`

Retrieve multiple policies in a single request with strategy-based version selection.

**Request Body:**
```json
[
  {
    "name": "rate-limiting",
    "version": "1.1.0",
    "versionResolution": "exact"
  },
  {
    "name": "jwt-authentication", 
    "version": "2.1",
    "versionResolution": "minor"
  },
  {
    "name": "cors-policy",
    "version": "1",
    "versionResolution": "major"  
  },
  {
    "name": "api-throttling",
    "version": ""
  }
]
```

**Version Resolution Options:**
- `exact`: Get the exact version specified in `version` (required)
- `minor`: Get the latest patch version within the specified minor version (default)
- `major`: Get the latest minor version within the specified major version
- If no `versionResolution` is specified, defaults to `minor`

```bash
curl -X POST "$API_HOST/api/v1/policies/resolve" \
  -H "Content-Type: application/json" \
  -d '[
    {
      "name": "rate-limiting",
      "version": "1.1.0", 
      "versionResolution": "exact"
    },
    {
      "name": "jwt-authentication",
      "version": "2.1"
    }
  ]'
```

**Response (200):**
```json
{
  "data": [
    {
      "policy_name": "rate-limiting",
      "version": "1.1.0"
    },
    {
      "policy_name": "jwt-authentication", 
      "version": "2.1.0"
    }
  ],
  "meta": {
    "trace_id": "abc123",
    "timestamp": "2025-12-16T10:00:00Z",
    "request_id": "xyz123"
  }
}
```

**Constraints:**
- Maximum 100 policies per batch request
- Policies that cannot be found are silently omitted from response
- Version format must be `d.d.d` (e.g., "1.2.3", not "v1.2.3")

## Policy Publishing (Internal)

### Publish Policy Minor Version

**POST** `/api/v1/internal/policies/{name}/versions/{version}`

Publish a policy minor version with metadata and documentation. This is the first stage of the two-stage publishing process.

**Path Parameters:**
- `name` (string): Policy name (e.g., "rate-limiting")
- `version` (string): Minor version in format "major.minor" (e.g., "1.1")

**Request Body (multipart/form-data):**
- `metadata` (JSON string): Policy metadata as JSON string
- `docs` (file): ZIP file containing Markdown documentation files

**Metadata JSON Structure:**
```json
{
  "displayName": "Rate Limiting Policy",
  "provider": "WSO2", 
  "description": "Controls the number of requests per time window",
  "categories": ["security", "traffic-control"]
}
```

**Documentation ZIP Structure:**
```
docs.zip
├── overview.md
├── configuration.md
├── examples.md
├── faq.md
└── troubleshooting.md
```

```bash
curl -X POST "$API_HOST/api/v1/internal/policies/rate-limiting/versions/1.1" \
  -F "metadata={\"displayName\":\"Rate Limiting Policy\",\"provider\":\"WSO2\",\"description\":\"Controls API calls\",\"categories\":[\"security\"]}" \
  -F "docs=@docs.zip"
```

**Response (200):**
```json
{
  "data": {
    "policyName": "rate-limiting",
    "version": "1.1",
    "status": "published"
  },
  "meta": {
    "trace_id": "abc123",
    "timestamp": "2025-12-14T10:00:00Z",
    "request_id": "xyz123"
  }
}
```

### Release Policy Patch Version

**POST** `/api/v1/internal/policies/{name}/versions/{version}/release`

Release a policy patch version with the actual policy definition. This is the second stage of the publishing process.

**Path Parameters:**
- `name` (string): Policy name (e.g., "rate-limiting")
- `version` (string): Patch version in format "major.minor.patch" (e.g., "1.1.0")

**Request Body (multipart/form-data):**
- `definition` (file): YAML file containing the policy definition

**Policy Definition YAML Example:**
```yaml
name: rate-limiting
version: v1.1.0
description: |
  This policy provides the capability to limit the number of API requests per time window.
  It helps prevent API abuse and ensures fair usage across all consumers.

parameters:
  type: object
  properties:
    requestsPerMinute:
      type: integer
      description: Maximum number of requests allowed per minute
      minimum: 1
      maximum: 10000
      default: 100
    burstLimit:
      type: integer
      description: Maximum burst of requests allowed
      minimum: 1
      maximum: 1000
      default: 10
  required:
    - requestsPerMinute
  resolve:
    - requestsPerMinute
    - burstLimit

systemParameters:
  type: object
  properties: {}
```

```bash
curl -X POST "$API_HOST/api/v1/internal/policies/rate-limiting/versions/1.1.0/release" \
  -F "definition=@policy-definition.yaml"
```

**Response (200):**
```json
{
  "data": {
    "policyName": "rate-limiting",
    "version": "1.1.0", 
    "status": "released"
  },
  "meta": {
    "trace_id": "abc123",
    "timestamp": "2025-12-14T10:00:00Z",
    "request_id": "xyz123"
  }
}
```

## Error Responses

### Bad Request (400)

```json
{
  "code": 400,
  "message": "invalid version format",
  "description": "Version must be in format major.minor",
  "moreInfo": "",
  "error": []
}
```

### Not Found (404)

```json
{
  "code": 404,
  "message": "Policy not found",
  "description": "The requested policy does not exist",
  "moreInfo": "",
  "error": []
}
```

### Conflict (409) 

```json
{
  "code": 409,
  "message": "Policy version already exists",
  "description": "The policy version is immutable and already exists",
  "moreInfo": "",
  "error": []
}
```

### Internal Server Error (500)

```json
{
  "code": 500,
  "message": "Internal server error",
  "description": "An unexpected error occurred",
  "moreInfo": "",
  "error": []
}
```