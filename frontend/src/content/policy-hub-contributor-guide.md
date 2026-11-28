# Policy Contribution Guide

## 1. Introduction to Policy Hub

### 1.1 What is WSO2 Policy Hub?

WSO2 Policy Hub is the centralized marketplace and registry for reusable API gateway policies within API Management. It enables developers, enterprises, and the open community to discover, contribute, and consume policies that extend API Gateway and AI Gateway capabilities.

The Policy Hub plays a critical role in the API Management ecosystem by:
- Providing standardized discovery of reusable runtime behaviors
- Ensuring governance and quality control through PR reviews
- Managing semantic versioning and structured release processes
- Maintaining compatibility with the WSO2 Policy Engine

### 1.2 What is a Policy?

A Policy is a modular, reusable runtime component written in Go that executes within the WSO2 Policy Engine to modify, validate, secure, transform, monitor, or govern API traffic. Policies are designed to be stateless, ensuring thread-safety and scalability in high-throughput environments.

Key capabilities of policies include:
- Header modification and validation
- Payload validation and transformation
- Security rule enforcement
- Request/response transformation
- Monitoring and logging operations
- AI guardrail implementation

### 1.3 Policy Lifecycle Overview

The policy lifecycle encompasses the entire process from initial development to marketplace availability. This refers to the contribution and release lifecycle, not the runtime execution lifecycle within the Policy Engine.

1. **Development**: Contributors implement policies following established guidelines
2. **Submission**: Changes are submitted via pull requests to the [gateway-controllers repository](https://github.com/wso2/gateway-controllers)
3. **Review**: WSO2 committers conduct technical and quality reviews
4. **Integration**: Approved changes are merged into the main branch
5. **Release**: WSO2 handles automated releases and versioning
6. **Publication**: Policies become available in the Policy Hub Marketplace

This structured approach ensures consistency, quality, and reliability across all contributed policies.

---

## 2. Policy Versioning Model

Policy Hub follows **strict Semantic Versioning**.

Format:

```
MAJOR.MINOR.PATCH
```

Example:

```
1.0.0
2.3.1
3.0.0
```

### 2.1 What Each Version Means

#### PATCH (X.Y.Z)

Used for:

* Bug fixes
* Performance improvements
* Internal refactoring

Rules:
- Only implementation code within `/src` may be modified
- The `policy-definition.yaml` file must remain unchanged
- The `metadata.json` file must remain unchanged
- Documentation must remain unchanged
- No behavioral changes are permitted

PATCH versions are strictly limited to implementation-only fixes.

#### MINOR (X.Y.0)

Used for:
- Backward-compatible feature additions
- New optional parameters

Rules:
- Implementation code in `/src` may be updated
- The `policy-definition.yaml` file may be updated to add new parameters
- Documentation must be created for the new version along with the `metadata.json` file
- All changes must maintain backward compatibility

Documentation is versioned at MINOR level.

#### MAJOR (X.0.0)

Used for:
- Breaking changes that require migration
- Parameter removals or modifications
- Behavior changes that affect compatibility
- Contract changes that break existing implementations

Rules:
- Must create a new `/vN/` directory under the policy folder
- Must create new documentation version folder
- Must follow Go semantic import versioning rules
- Must include migration guide in documentation

---

## 3. How to Contribute

### 3.1 Contribution Types

Contributions to WSO2 Policy Hub fall into several categories, each with specific requirements and impacts on versioning:

- **New Policy**: Creation of entirely new policy implementations starting at version 1.0.0
- **Bug Fix (Patch)**: Resolution of defects, performance improvements, or security fixes without behavioral changes
- **Feature Enhancement (Minor)**: Addition of backward-compatible features or configuration options
- **Breaking Change (Major)**: Modifications that introduce incompatible changes requiring migration
- **Documentation Improvement**: Updates to existing documentation without code changes

### 3.2 Contribution Workflow

The contribution process follows a standardized workflow to ensure quality and consistency:

1. **Fork Repository**: Create a fork of the [wso2/gateway-controllers repository](https://github.com/wso2/gateway-controllers)
2. **Implement Changes**: Develop policy code, tests, and documentation according to guidelines
3. **Add Documentation**: Create or update documentation as required by contribution type
4. **Submit Pull Request**: Target the appropriate branch with comprehensive changes
5. **Review Process**: Address feedback from WSO2 committers
6. **Release and Publication**: WSO2 manages automated releases and marketplace publication

All contributions must include appropriate test coverage and follow the established code standards.

### 3.3 Branching Strategy

**Contributor Responsibilities:**
- Contributors must not create tags or releases
- Contributors must not publish releases independently
- Contributors must not create release branches

**Note**: Only WSO2 maintainers perform releases and manage the release process.

**Pull Request Target Branches:**

For **PATCH** versions:
- Target branch: `<policy-name>/vX.Y.x`
- Example: `rate-limit/v2.3.x`

For **MINOR or MAJOR** versions:
- Target branch: `main`
- Maintainers will determine the appropriate release branch and freeze timing

---

## 4. How to Implement a Policy

### 4.1 Repository Structure

The [gateway-controllers repository](https://github.com/wso2/gateway-controllers) follows a structured organization to manage multiple policy versions and documentation:

```
policies/
├── your-policy/                    # Policy implementation (v1.x)
│   ├── go.mod                      # Go module definition
│   ├── yourpolicy.go               # Policy implementation
│   ├── policy-definition.yaml      # Policy configuration
│   └── v2/                         # Major version directory (v2.x+)
│       ├── go.mod
│       ├── yourpolicy.go
│       └── policy-definition.yaml
docs/
├── your-policy/                    # Documentation root
│   ├── v1.0/                       # Minor version documentation
│   │   ├── metadata.json           # Marketplace metadata
│   │   ├── docs/
│   │   │   ├── overview.md         # Usage documentation
│   │   │   └── faq.md              # Frequently asked questions
│   │   └── assets/                 # Images and diagrams
│   ├── v1.1/                       # Subsequent minor versions
│   └── v2.0/                       # Major version documentation
```

The policy folder name (e.g., `your-policy`) must match the policy name used in the policy-definition.yaml and other references. This ensures consistency across the repository structure.

Major versions require separate `/vN/` directories in the policies folder, while minor and patch versions share the base directory. Documentation always requires separate version folders for each minor and major release.

### 4.2 Creating a Completely New Policy

New policies must include the following files and structure:

- **go.mod**: Go module definition with proper import path
- **yourpolicy.go**: Complete Go implementation with required interfaces
- **policy-definition.yaml**: Parameter schema and configuration
- **docs/v1.0/metadata.json**: Marketplace metadata
- **docs/v1.0/docs/**: Usage documentations

The policy name must be globally unique, follow kebab-case naming conventions, and match the policy folder name in the repository (e.g., `your-policy`). Implementation must adhere to the Policy interface and include comprehensive error handling and validation.

### 4.3 Creating a Major Version

Major versions are required when introducing breaking changes:

- Create new `/vN/` directory under policies/your-policy/
- Implement complete policy code in the new version directory
- Update go.mod with appropriate module path
- Create new documentation folder (e.g., docs/your-policy/v2.0/)
- Include migration guide in documentation
- Maintain backward compatibility in import paths where possible

Major versions reset minor and patch numbers to zero.

### 4.4 Creating a Minor Version

Minor versions add backward-compatible features:

- Update existing policy code in base directory
- Modify policy-definition.yaml if new parameters are added
- Create new documentation folder (e.g., docs/your-policy/v1.1/)
- Include feature documentation and usage examples
- Ensure all existing functionality remains intact

### 4.5 Creating a Patch Version

Patch versions are limited to bug fixes:

- Update source code only in existing directories
- No changes to policy-definition.yaml
- Optional documentation updates in existing version folders
- No behavioral changes or new features
- Focus on defect resolution and performance improvements

---

## 5. Policy Definition File

### 5.1 Purpose of policy-definition.yaml

The policy-definition.yaml file defines the policy's integration with the gateway, specifying supported flows, processing mode, parameter validation, and metadata. It serves as the contract between the policy implementation and the Policy Engine.

### 5.2 Required Fields

The file must include:
- **name**: Unique policy identifier (kebab-case)
- **version**: Semantic version string
- **description**: Human-readable policy description
- **parameters**: JSON Schema defining configuration parameters

### 5.3 Parameter Schema Rules

Parameters are defined using JSON Schema with specific validation rules:

```yaml
name: "your-policy"
version: "1.0.0"
description: "Policy description"

parameters:
  type: object
  additionalProperties: false
  required: ["message"]
  properties:
    enabled:
      type: boolean
      description: "Enable or disable the policy"
      default: true
    message:
      type: string
      description: "Message to add to headers"
      minLength: 1
    headers:
      type: object
      description: "Custom headers to add"
      additionalProperties:
        type: string
```

Key guidelines:
- Use `additionalProperties: false` to prevent unexpected parameters
- Define required fields in the `required` array
- Provide descriptive field documentation
- Include default values where appropriate
- Validate parameter types and constraints

---

## 6. Policy Runtime Lifecycle

Policies execute in phases:

1. **Configuration Time** → `Validate()`
2. **Engine Build Time** → `Mode()`
3. **Runtime Request** → `OnRequest()`
4. **Runtime Response** → `OnResponse()`

### 6.1 Mode()

Defines buffering requirements.

Available modes:
- **SKIP**: Ignore the component entirely
- **PROCESS**: Access and modify headers only
- **BUFFER**: Load entire body into memory for processing
- **STREAM**: Process body as stream for memory-efficient handling of large payloads

**Important**: Use STREAM mode for large payloads to avoid memory constraints and ensure optimal performance.

### 6.2 Actions

Policies return specific action types:
- `UpstreamRequestModifications`: Modify requests before forwarding upstream
- `ImmediateResponse`: Return response immediately without upstream call
- `UpstreamResponseModifications`: Modify responses from upstream services

**Important**: Returning `ImmediateResponse` terminates the pipeline execution and prevents further policy processing.

### 6.3 SharedContext

SharedContext enables data sharing between request and response processing phases within the same policy execution.

Common use cases:
- Store validation results during request processing for use in response handling
- Cache computed values to avoid reprocessing in the response phase
- Maintain state information required across both request and response phases

---

## 7. Policy Documentation

### 7.1 Documentation Directory Structure

Documentation follows a versioned structure under docs/your-policy/:

- **v1.0/**: Initial release documentation
- **v1.1/**: Minor version updates
- **v2.0/**: Major version documentation

Each version folder contains:
- metadata.json: Marketplace information
- docs/: Folder containing multiple Markdown documentation files organized hierarchically (e.g., overview.md, configuration.md, examples/, troubleshooting.md)
- assets/: Supporting images and diagrams

### 7.2 Markdown Documentation Guidelines

Documentation must include at least:
- **overview.md**: Comprehensive usage guide with examples

Additional markdown files can be organized hierarchically as needed (e.g., configuration.md, examples.md, api-reference.md).

All documentation should include:
- Clear section headers and navigation
- Code examples with syntax highlighting
- Parameter descriptions matching policy-definition.yaml

Best practices:
- Use consistent formatting and terminology
- Include practical examples and use cases
- Document limitations and known issues
- Provide migration guides for major versions

### 7.3 metadata.json Structure

The metadata.json file contains marketplace information:

```json
{
  "name": "your-policy",
  "displayName": "Your Policy Name",
  "provider": "WSO2",
  "description": "Brief policy description",
  "categories": ["Security"]
}
```

Valid categories include: Security, Analytics & Monitoring, Transformation, Logging, AI, MCP, Guardrails.

---

## 8. Policy Implementation – Code-Level Guidelines

### 8.1 Required Go Interfaces

Policies must implement the policy.Policy interface with these methods:

```go
// GetPolicy creates and returns a policy instance
func GetPolicy(metadata policy.PolicyMetadata, params map[string]interface{}) (policy.Policy, error)

// Mode defines processing requirements
func (p *YourPolicy) Mode() policy.ProcessingMode

// OnRequest processes incoming requests
func (p *YourPolicy) OnRequest(ctx *policy.RequestContext, params map[string]interface{}) policy.RequestAction

// OnResponse processes outgoing responses (optional)
func (p *YourPolicy) OnResponse(ctx *policy.ResponseContext, params map[string]interface{}) policy.ResponseAction
```

### 8.2 Processing Modes

The Mode() method specifies which request/response components to process:

```go
func (p *YourPolicy) Mode() policy.ProcessingMode {
    return policy.ProcessingMode{
        RequestHeaderMode:  policy.HeaderModeProcess,  // Process, Skip, Buffer, Stream
        RequestBodyMode:    policy.BodyModeSkip,
        ResponseHeaderMode: policy.HeaderModeSkip,
        ResponseBodyMode:   policy.BodyModeSkip,
    }
}
```

Available modes:
- **HeaderModeProcess**: Access and modify headers
- **BodyModeSkip**: Ignore body content
- **BodyModeBuffer**: Load entire body into memory
- **BodyModeStream**: Process body as stream (memory-efficient for large payloads)

### 8.3 Best Practices

- **Stateless Design**: Avoid storing state between requests
- **Error Handling**: Return appropriate error responses for invalid configurations
- **Logging**: Use slog for debug and operational logging
- **Performance**: Minimize processing overhead and memory usage
- **Validation**: Thoroughly validate all input parameters

### 8.5 Go Module Rules

Go enforces semantic import versioning.

Valid:

```
example.com/policy/add-header
example.com/policy/add-header/v2
```

Invalid:

```
example.com/policy/add-header/v1
```

**Go Module Versioning Rules:**
- v1 modules: No version suffix in import path
- v2+ modules: Must include `/vN` suffix in import path
- Breaking changes: Require new major version directory structure

This follows Go's semantic import versioning specification to ensure proper dependency management.

### 8.6 Testing Guidelines

Comprehensive testing is required:

**Unit Tests**:
- Test OnRequest/OnResponse with mock contexts
- Validate parameter handling and error conditions
- Verify header/body modifications

**Integration Tests**:
- Test with sample requests and responses
- Validate parameter schema compliance
- Check for memory leaks in streaming scenarios

**Edge Cases**:
- Invalid parameters
- Large payloads
- Concurrent requests
- Error conditions

---

## 9. Version Immutability Rules

**Critical Requirements:**
- Published versions must never be modified after release
- PATCH versions are restricted to implementation changes only
- Documentation and schema changes are prohibited in PATCH versions
- Production releases are immutable and cannot be altered

These rules ensure version stability and prevent breaking changes in deployed environments.

---

## 10. Getting Help

### Resources
- **Issues**: [GitHub Issues](https://github.com/wso2/gateway-controllers/issues)
- **Discussions**: [GitHub Discussions](https://github.com/wso2/gateway-controllers/discussions)
- **Documentation**: [Project README](https://github.com/wso2/gateway-controllers#readme)
- **Repository**: [WSO2 Gateway Controllers](https://github.com/wso2/gateway-controllers)

### First Time Contributing?
1. Fork the [WSO2 Gateway Controllers repository](https://github.com/wso2/gateway-controllers)
2. Review existing policies for implementation examples
3. Follow the contribution workflow outlined in Section 2
4. Engage with the community through GitHub Discussions for guidance

---