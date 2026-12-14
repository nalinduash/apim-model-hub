# Provider Contribution Guide

## 1. Introduction to Model Hub

### 1.1 What is WSO2 Model Hub?

WSO2 Model Hub is the public, versioned catalog of the LLM providers and models the AI Gateway supports. It is built the way Policy Hub is built for policies: definitions are contributed to the [gateway-controllers repository](https://github.com/wso2/gateway-controllers), reviewed, and published to the Hub.

The Model Hub plays a critical role in the AI Gateway ecosystem by:
- Providing standardized discovery of the providers the gateway can route to
- Publishing the prices and limits the `llm-cost` policy uses for every model
- Ensuring governance and quality control through PR reviews and a validator
- Managing versioning and structured release of provider definitions

### 1.2 What is a Provider?

A Provider is a definition, never code. It describes how the gateway talks to an LLM service: the template whose request format the service speaks, where it is hosted, how the gateway sends the key, and where the gateway reads token counts and the model name. A Hub entry becomes the `LlmProviderTemplate` resource the gateway already understands, so the Hub describes a provider but never sits on the request path.

A provider whose API speaks the request format of a template the gateway already ships (`openai`, `anthropic`, `gemini`, `mistralai`, `awsbedrock`, `azure-openai`, `azureai-foundry`, `typesafe`) is added with definition files only. A new request format needs a transformer policy first, which goes through Policy Hub review.

### 1.3 What is a Model?

A Model is one entry of a provider's `models.json`: the model's name and its `pricing`, exactly as they appear in the gateway's `model_prices.json`. The `llm-cost` policy looks the name up as written and picks its fee logic from `pricing.provider`, so names and fields must match the pricing file.

### 1.4 Provider Lifecycle Overview

The provider lifecycle encompasses the entire process from writing a definition to its availability in the Hub:

1. **Definition**: Contributors write `provider.yaml`, `models.json` and an optional icon
2. **Validation**: The validator checks the files, as a pull request would
3. **Submission**: Changes are submitted via pull requests to the [gateway-controllers repository](https://github.com/wso2/gateway-controllers)
4. **Review**: WSO2 committers conduct technical and pricing reviews
5. **Integration**: Approved changes are merged into the main branch
6. **Publication**: WSO2 publishes the provider version to the Model Hub

This structured approach ensures consistency, quality, and reliability across all contributed providers.

---

## 2. Provider Versioning Model

Model Hub versions each provider separately. A provider folder is named by its `MAJOR.MINOR` version, and every release of that version gets a `PATCH` number.

Format:

```
MAJOR.MINOR        the definition folder, e.g. v1.0
MAJOR.MINOR.PATCH  a release of it, e.g. 1.0.0
```

### 2.1 What Each Version Means

#### PATCH (X.Y.Z)

Used for:
- Fixes to the template spec (token count paths, model name paths)
- Corrections that do not change how the provider is used

Rules:
- The provider definition is released again with its regenerated templates
- The provider's display name, hosting, outbound template and auth must remain unchanged
- A released patch version can never be released again

#### MINOR (X.Y.0)

Used for:
- New or changed models and prices
- New optional connection details or links
- A new icon

Rules:
- Model and metadata changes are published to the existing minor version
- The Hub replaces a version's models as a whole when its `models.json` changes
- All changes must keep existing gateway templates working

#### MAJOR (X.0.0)

Used for:
- A different outbound template or authentication scheme
- Changes that require users to recreate their provider in AI Workspace

Rules:
- Must create a new `v<X>.0` folder under the provider folder
- The previous version stays published, so existing users are not affected

---

## 3. How to Contribute

### 3.1 Contribution Types

Contributions to WSO2 Model Hub fall into several categories:

- **New Provider**: A provider whose outbound template the gateway already ships, starting at version 1.0
- **New or Changed Models**: New models, new prices or deprecation dates for an existing provider
- **Price Verification**: Moving a model from `unverified` to `verified` after reading the provider's pricing page
- **Definition Fix (Patch)**: A fix to the template spec of a released version
- **Breaking Change (Major)**: A new version folder for a provider whose API changed incompatibly

### 3.2 Contribution Workflow

The contribution process follows a standardized workflow to ensure quality and consistency:

1. **Fork Repository**: Create a fork of the [wso2/gateway-controllers repository](https://github.com/wso2/gateway-controllers)
2. **Write Definitions**: Add or change the files under `model-hub/providers/`
3. **Validate**: Run the validator and the tests from the `model-hub` folder
4. **Submit Pull Request**: Target the `main` branch with the changed files
5. **Review Process**: Address feedback from WSO2 committers
6. **Publication**: WSO2 publishes the merged provider version to the Hub

### 3.3 Branching Strategy

**Contributor Responsibilities:**
- Contributors must not create tags or releases
- Contributors must not publish to the Hub independently
- Contributors must not set certification levels

**Note**: Only WSO2 maintainers publish to the Model Hub and manage the release process.

---

## 4. How to Add a Provider

### 4.1 Repository Structure

The `model-hub` folder of the [gateway-controllers repository](https://github.com/wso2/gateway-controllers) holds the definitions and the tools that check and publish them:

```
model-hub/
  providers/<name>/v<X.Y>/
    provider.yaml   ProviderDefinition: the template spec plus catalog fields
    models.json     ModelList: the provider's models and their prices
    icon.png        optional, PNG only
  catalog/          loading, validation, projections and the publish files
  reconcile/        the pricing comparison with LiteLLM
  cmd/              validate, publish-files, reconcile, seed
  testdata/         snapshots of today's templates and pricing file
```

### 4.2 Creating a New Provider

1. Create `providers/<name>/v1.0/`. The name is lower case letters, digits and hyphens.
2. Write `provider.yaml` (see Section 5).
3. Write `models.json` (see Section 6). A self-hosted provider may list no models.
4. Add `icon.png` if the provider has a logo (see Section 7).
5. Run the validator (see Section 8).

[`providers/vllm`](https://github.com/wso2/gateway-controllers/tree/main/model-hub/providers/vllm/v1.0) is the example: an OpenAI-compatible, self-hosted server.

### 4.3 Adding or Changing Models

Edit the provider's `models.json`. Keep each model's name and pricing fields exactly as in the gateway's pricing file, and set its `status` honestly (see Section 6.2).

### 4.4 Creating a Major Version

Copy the latest `v<X>.0` folder to `v<X+1>.0`, make the incompatible changes there, and leave the previous folder as it is.

---

## 5. Provider Definition File

### 5.1 Purpose of provider.yaml

The `provider.yaml` file is a `ProviderDefinition`. It holds what the Hub shows about the provider and the `LlmProviderTemplate` spec the gateway imports. The Hub generates the gateway template and the platform template AI Workspace imports from it.

### 5.2 Fields

| Field | Meaning |
| --- | --- |
| `metadata.name` | The provider name, the same as its folder |
| `metadata.version` | The `MAJOR.MINOR` version, the same as its folder |
| `spec.displayName` | The name the Hub and AI Workspace show |
| `spec.description` | One or two sentences about the provider |
| `spec.outboundTemplate` | The handle of the template whose request format the provider speaks |
| `spec.hosting` | `hosted`, or `self-hosted` for a server the user runs |
| `spec.defaultUrl` | The provider's base URL. `https` for hosted providers. Leave it out when every user has their own (Azure, Bedrock, vLLM) |
| `spec.auth` | How the gateway sends the key |
| `spec.links` | Optional logo and OpenAPI links, on `raw.githubusercontent.com` only |
| `spec.template` | The `LlmProviderTemplate` spec: where the gateway reads token counts and the model name |

### 5.3 Example

```yaml
apiVersion: modelhub.api-platform.wso2.com/v1alpha1
kind: ProviderDefinition
metadata:
  name: vllm
  version: "1.0"
spec:
  displayName: vLLM
  description: A self-hosted vLLM inference server, reached through its OpenAI-compatible API.
  outboundTemplate: openai
  hosting: self-hosted
  auth:
    type: apiKey
    header: Authorization
    valuePrefix: 'Bearer '
  template:
    groupId: wso2-vllm
    managedBy: wso2
    version: v1.0
    promptTokens:
      location: payload
      identifier: $.usage.prompt_tokens
    completionTokens:
      location: payload
      identifier: $.usage.completion_tokens
    totalTokens:
      location: payload
      identifier: $.usage.total_tokens
    requestModel:
      location: payload
      identifier: $.model
    responseModel:
      location: payload
      identifier: $.model
```

---

## 6. Models File

### 6.1 models.json Structure

```json
{
  "apiVersion": "modelhub.api-platform.wso2.com/v1alpha1",
  "kind": "ModelList",
  "provider": "anthropic",
  "models": [
    {
      "name": "claude-3-5-haiku-20241022",
      "status": "unverified",
      "pricing": {
        "input_cost_per_token": 8e-7,
        "output_cost_per_token": 0.000004,
        "max_input_tokens": 200000,
        "max_output_tokens": 8192,
        "provider": "anthropic"
      }
    }
  ]
}
```

Field names in `pricing` follow the gateway's pricing file, which matches LiteLLM's.

### 6.2 Model Fields

| Field | Meaning |
| --- | --- |
| `name` | The model name, exactly as the pricing file writes it. It may hold `/` |
| `status` | `unverified` (imported), `cross-checked` (agrees with LiteLLM) or `verified` (a person read the provider's pricing page) |
| `source`, `checkedOn` | The pricing page and the date it was read. Required for `verified` |
| `deprecationDate`, `successor` | When the provider retires the model, and what replaces it |
| `pricing` | The model's entry in the gateway's `model_prices.json` |

The Hub shows each model's status next to its prices, so users know how far a price has been checked.

---

## 7. Provider Icons

- Icons are optional and must be PNG files named `icon.png`, checked by content
- Keep icons square and small; the Hub shows them at up to 80 pixels
- When a version is published again without its icon, the Hub keeps the icon it already has

---

## 8. Validation and Certification

### 8.1 Running the Checks

Run from the `model-hub` folder. Go is the only requirement.

```bash
# Check every definition, as a pull request would.
go run ./cmd/validate

# Run the tests.
go test ./...
```

### 8.2 What the Checks Guard Against

| Risk | Check |
| --- | --- |
| A typo or an injected field | Unknown fields are rejected |
| A harmful URL | `https` only for hosted providers, no credentials in URLs, links on one allowed host |
| A slow or harmful expression | Identifiers are at most 256 characters, payload paths start with `$`, path patterns must compile |
| A script in an icon | Icons must be PNG, checked by content |
| An oversized file | Size limits on every file |
| A price that changes cost reporting | Unknown pricing fields, negative prices and unknown provider names are rejected |

### 8.3 Certification Levels

| Level | Earned when | Available |
| --- | --- | --- |
| Validated | The files are well formed and pass the validator | Yes |
| Conformant | The conformance suite passes against recorded replies | Not yet |
| Certified | The conformance suite passes against the real provider | Not yet |

The publish step sets the level. A definition file cannot claim one.

---

## 9. Publication

Maintainers publish merged definitions; contributors never call the Hub directly.

1. `go run ./cmd/publish-files -name <name> -version <X.Y> -out dist/<name>-<X.Y>` writes the files for one provider version: `provider.yaml`, `gateway-template.yaml` and `platform-template.json` for release, and `metadata.json`, `models.json` and `icon.png` (when present) for publishing. It refuses to write anything if any provider fails validation. The Release Provider and Publish Provider workflows run it.
2. Each provider version is published to the Hub's internal API in two stages:
   - **Release** (`POST /api/v1/internal/providers/{name}/versions/{X.Y.Z}/release`): the definition, the gateway template and the platform template
   - **Publish** (`POST /api/v1/internal/providers/{name}/versions/{X.Y}`): the metadata, `models.json` and the icon
3. The Hub compares checksums, so publishing unchanged files changes nothing, and new models replace the old ones in one transaction.

---

## 10. Version Immutability Rules

**Critical Requirements:**
- Released patch versions must never be modified after release
- A version's outbound template, hosting and auth must not change; create a new major version instead
- Certification levels are set by the publish step only
- Models are replaced as a whole when a version's `models.json` changes

These rules ensure version stability and prevent breaking changes for providers already in use.

---

## 11. Getting Help

### Resources
- **Issues**: [GitHub Issues](https://github.com/wso2/gateway-controllers/issues)
- **Discussions**: [GitHub Discussions](https://github.com/wso2/gateway-controllers/discussions)
- **Documentation**: [Project README](https://github.com/wso2/gateway-controllers#readme)
- **Repository**: [WSO2 Gateway Controllers](https://github.com/wso2/gateway-controllers)

### First Time Contributing?
1. Fork the [WSO2 Gateway Controllers repository](https://github.com/wso2/gateway-controllers)
2. Review existing providers, such as vLLM, for examples
3. Follow the contribution workflow outlined in Section 3
4. Engage with the community through GitHub Discussions for guidance
