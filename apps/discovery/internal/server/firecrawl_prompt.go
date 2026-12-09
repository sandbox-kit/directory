package server

const sandboxDiscoveryPrompt = `Find companies that provide sandbox environments for AI agents, hosted CI runners, or both.

For each company, gather from official sources when possible:
- Company name, short description, logo URL, website URL, and documentation URL
- Which offerings they provide: AI agent sandboxes, CI runners, or both
- For each sandbox product: name, purpose, isolation_summary, and isolation_tags (see tagging rules below).
- Isolation tagging rules:
  - Assign one tag per distinct isolation mechanism the product supports. A provider with multiple sandboxes or tiers may expose several tags across products.
  - Tags must be unique within each sandbox and within the provider-level isolation_tags list (deduplicate when merging across sandboxes).
  - Use ONLY canonical tag ids from the JSON schema enum on isolation_tags (each enum value has a one-line description in the schema). Prefer specific technology over generic labels when docs allow it—for example firecracker_kvm_microvm vs qemu_kvm_microvm vs cloud_hypervisor_kvm_microvm, not a made-up microvm label. Apply the same disambiguation elsewhere (gvisor_sentry_userspace_kernel vs gvisor_platform_kvm, kata_containers_oci vs runc_linux_namespaces_cgroups, chromium_site_per_process vs generic browser labels, aws_nitro_enclave vs other confidential compute tags).
  - When docs only give a generic claim, use unclassified_isolation and explain the gap in isolation_summary; do not invent new tag ids.
  - At provider level, set isolation_tags to the sorted unique union of every tag from that company's sandbox products (empty when provides_ai_agent_sandbox is false).
- Use security, architecture, or trust docs. Capture isolation layers they describe (compute, kernel/hypervisor, namespace/cgroup, runtime, browser/process, network, storage, hardware attestation, proprietary stacks). Do not treat any example technology list as exhaustive.
- Sandbox pricing (provider-level pricing object): document how this vendor charges, not just dollar amounts. Providers differ widely—examples seen in the market include: per-second compute while a sandbox runs (vCPU/core and RAM/GiB metered separately); billing on reserved capacity vs actual usage vs max(reserved, actual) per second; flat subscription plus usage; included credits (one-time or monthly); paid concurrency or seat limits; GPU, OS (Windows/macOS), persistent disk/volume/snapshot storage, egress, or API-call line items; minimum resource floors per sandbox; charges continuing for idle/container keep-warm time vs compute stopping when paused/killed; enterprise commits. Use pricing.model_tags with ONLY ids from the schema enum (combine multiple when needed). Capture metered dimensions in pricing.billing_dimensions using ONLY schema enum ids; use [] when pricing is purely flat subscription with no usage meters. List known rates in usage_rates when published, and explain paused/idle behavior in idle_or_paused_behavior. Link official pricing/billing docs in pricing_documentation_url.
- Whether the product is currently active (signups, docs, or changelog updated recently; not shut down or deprecated)
- Funding status: determine if the company is bootstrapped or venture/investor-funded; summarize known rounds or investors when public

Only include companies that appear active today. Exclude vendors that are discontinued unless explicitly noting inactive status.

Cast a wide net across the market. Include pricing details even when only summarized on a pricing page.`