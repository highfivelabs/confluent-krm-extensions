# confluent-krm-extensions

Kubernetes kinds for the Confluent Cloud configuration that Terraform's
`confluentinc/confluent` provider manages and that no operator does.
Confluent for Kubernetes (CFK) deploys Confluent Platform. Some of what it
manages, such as topics, can also be in Confluent Cloud, so this repository
leaves topics, schemas and schema exporters to it. Its connectors and role bindings are Confluent Platform's
own: they cannot reach Confluent Cloud's managed connectors or its access
control, which have kinds here. So do cluster links, which CFK can make too.

By the numbers: `confluentinc/confluent` is the #18 Terraform provider by downloads
(620,704,761); version 2.95.0 has 70 resources. Operators
cover 3. This repository adds **81 kinds**: 65 standing in for
**66 more** of the other 67, plus 16 for API resources without standalone
Terraform types. The one remaining Terraform type is under "Not covered".
The API has 85 resources that can be declared, and **83 have a kind** (97%):
[docs/coverage](docs/coverage/README.md) lists them all, and
[priority.csv](docs/coverage/priority.csv) says why the other 2 have none.

**Two kinds of host.** Most kinds call the control plane at
api.confluent.cloud. The Schema Registry, Stream Catalog, Kafka REST and
Flink SQL kinds call a data-plane endpoint of their own (see "Data-plane kinds").

**Readiness.** Every kind passes create, update, drift repair and delete
against a fake built from the same descriptors (`TestEveryKindOnFake`).
The kinds marked `live` in `zz_generated.report.md` have also passed them
against the real API (`hack/live/records.json`); treat the rest, including
every kind that needs a Dedicated or Enterprise cluster or private
networking, as untested there until they have.

## How it works

The kinds are generated, not hand-written. `hack/gen/vendor.yaml` pins
Confluent Cloud's OpenAPI spec; [krm-rest-runtime](https://github.com/highfivelabs/krm-rest-runtime)'s
generator finds every resource the API exposes in a create/read/update/delete
shape and keeps those that stand in for a Terraform resource in the gap list
(`hack/gen/terraform-gaps.json`) or appear in `overrides.apiResources`. It writes:

- `types.yaml`: per kind, its API calls, path parameters and Terraform equivalents
- `config/crds/`: one CRD per kind, its spec the API's request body
- `zz_generated.report.md`: the full list

One generic manager (`cmd/manager`) runs every kind on krm-rest-runtime's
reconciler: it creates the resource, reads it back every 10 minutes and
puts back anything changed outside Kubernetes, and deletes it with the
object. Spec fields keep Confluent Cloud's own names, so the API reference
applies field for field. Path parameters are spec fields too.

Hand corrections to the automatic matching (a Terraform type matched to
the wrong API path, or not matched) are in `vendor.yaml`'s `overrides`.

## Install

```sh
kubectl kustomize config/default | KO_DOCKER_REPO=<registry> ko resolve -f - | kubectl apply --server-side -f -
```

Then, in each namespace that manages Confluent Cloud, a Secret with
`apiKey`, `apiSecret` and a Connection named `default`
(`config/samples/connection.yaml`). Objects use it unless
`spec.connectionRef.name` names another. Secret values (tokens, passwords,
secret values) go in a Kubernetes Secret, not the spec:
`spec.secretRefs: {<field>: {name, key}}` fills that body field.

To run only some API groups, install those groups' CRDs from `config/crds`
and pass `--groups` to the manager.

## Kinds

| Kind | Terraform equivalent | Shape | Read |
| --- | --- | --- | --- |
| `access.confluent.hfl.dev/v1alpha1` `AccessPoint` | `confluent_access_point` | crud | `GET /networking/v1/access-points/{id}` |
| `api.confluent.hfl.dev/v1alpha1` `ApiKey` | `confluent_api_key` | crud | `GET /iam/v2/api-keys/{id}` |
| `api.confluent.hfl.dev/v1alpha1` `ApiKeyOrganizationConfiguration` | none | settings | `GET /iam/v2/api-key-org-settings` |
| `business.confluent.hfl.dev/v1alpha1` `BusinessMetadata` | `confluent_business_metadata` | crud | `GET /catalog/v1/types/businessmetadatadefs/{bmName}` |
| `business.confluent.hfl.dev/v1alpha1` `BusinessMetadataBinding` | `confluent_business_metadata_binding` | crud | `GET /catalog/v1/entity/type/{typeName}/name/{qualifiedName}/businessmetadata` |
| `byok.confluent.hfl.dev/v1alpha1` `ByokKey` | `confluent_byok_key` | crud | `GET /byok/v1/keys/{id}` |
| `catalog.confluent.hfl.dev/v1alpha1` `CatalogEntityAttributes` | `confluent_catalog_entity_attributes` | settings | `GET /catalog/v1/entity/type/{typeName}/name/{qualifiedName}` |
| `catalog.confluent.hfl.dev/v1alpha1` `CatalogIntegration` | `confluent_catalog_integration` | crud | `GET /tableflow/v1/catalog-integrations/{id}` |
| `certificate.confluent.hfl.dev/v1alpha1` `CertificateAuthority` | `confluent_certificate_authority` | crud | `GET /iam/v2/certificate-authorities/{id}` |
| `certificate.confluent.hfl.dev/v1alpha1` `CertificatePool` | `confluent_certificate_pool` | crud | `GET /iam/v2/certificate-authorities/{certificate_authority_id}/identity-pools/{id}` |
| `connect.confluent.hfl.dev/v1alpha1` `ConnectArtifact` | `confluent_connect_artifact` | crud | `GET /cam/v1/connect-artifacts/{id}` |
| `connect.confluent.hfl.dev/v1alpha1` `Connector` | `confluent_connector` | upsert | `GET /connect/v1/environments/{environment_id}/clusters/{kafka_cluster_id}/connectors/{connector_name}` |
| `custom.confluent.hfl.dev/v1alpha1` `CustomCodeLogging` | none | crud | `GET /ccl/v1/custom-code-loggings/{id}` |
| `custom.confluent.hfl.dev/v1alpha1` `CustomConnectorPlugin` | `confluent_custom_connector_plugin` | crud | `GET /connect/v1/custom-connector-plugins/{id}` |
| `custom.confluent.hfl.dev/v1alpha1` `CustomConnectorPluginVersion` | `confluent_custom_connector_plugin_version` | crud | `GET /ccpm/v1/plugins/{plugin_id}/versions/{id}` |
| `dns.confluent.hfl.dev/v1alpha1` `DnsForwarder` | `confluent_dns_forwarder` | crud | `GET /networking/v1/dns-forwarders/{id}` |
| `dns.confluent.hfl.dev/v1alpha1` `DnsRecord` | `confluent_dns_record` | crud | `GET /networking/v1/dns-records/{id}` |
| `environment.confluent.hfl.dev/v1alpha1` `Environment` | `confluent_environment` | crud | `GET /org/v2/environments/{id}` |
| `flink.confluent.hfl.dev/v1alpha1` `FlinkAgent` | none | crud | `GET /sql/v1/organizations/{organization_id}/environments/{environment_id}/databases/{kafka_cluster_id}/agents/{agent_name}` |
| `flink.confluent.hfl.dev/v1alpha1` `FlinkAgentTool` | none | crud | `GET /sql/v1/organizations/{organization_id}/environments/{environment_id}/databases/{database_name}/tools/{tool_name}` |
| `flink.confluent.hfl.dev/v1alpha1` `FlinkArtifact` | `confluent_flink_artifact` | crud | `GET /artifact/v1/flink-artifacts/{id}` |
| `flink.confluent.hfl.dev/v1alpha1` `FlinkComputePool` | `confluent_flink_compute_pool` | crud | `GET /fcpm/v2/compute-pools/{id}` |
| `flink.confluent.hfl.dev/v1alpha1` `FlinkComputePoolConfig` | `confluent_flink_compute_pool_config` | settings | `GET /fcpm/v2/compute-pool-config` |
| `flink.confluent.hfl.dev/v1alpha1` `FlinkConnection` | `confluent_flink_connection` | crud | `GET /sql/v1/organizations/{organization_id}/environments/{environment_id}/connections/{connection_name}` |
| `flink.confluent.hfl.dev/v1alpha1` `FlinkMaterializedTable` | `confluent_flink_materialized_table` | crud | `GET /sql/v1/organizations/{organization_id}/environments/{environment_id}/databases/{kafka_cluster_id}/materialized-tables/{table_name}` |
| `flink.confluent.hfl.dev/v1alpha1` `FlinkStatement` | `confluent_flink_statement` | crud | `GET /sql/v1/organizations/{organization_id}/environments/{environment_id}/statements/{statement_name}` |
| `gateway.confluent.hfl.dev/v1alpha1` `Gateway` | `confluent_gateway` | crud | `GET /networking/v1/gateways/{id}` |
| `group.confluent.hfl.dev/v1alpha1` `GroupMapping` | `confluent_group_mapping` | crud | `GET /iam/v2/sso/group-mappings/{id}` |
| `identity.confluent.hfl.dev/v1alpha1` `IdentityPool` | `confluent_identity_pool` | crud | `GET /iam/v2/identity-providers/{provider_id}/identity-pools/{id}` |
| `identity.confluent.hfl.dev/v1alpha1` `IdentityProvider` | `confluent_identity_provider` | crud | `GET /iam/v2/identity-providers/{id}` |
| `invitation.confluent.hfl.dev/v1alpha1` `Invitation` | `confluent_invitation` | crud | `GET /iam/v2/invitations/{id}` |
| `ip.confluent.hfl.dev/v1alpha1` `IpFilter` | `confluent_ip_filter` | crud | `GET /iam/v2/ip-filters/{id}` |
| `ip.confluent.hfl.dev/v1alpha1` `IpGroup` | `confluent_ip_group` | crud | `GET /iam/v2/ip-groups/{id}` |
| `kafka.confluent.hfl.dev/v1alpha1` `KafkaAcl` | `confluent_kafka_acl` | assoc | `GET /kafka/v3/clusters/{cluster_id}/acls` |
| `kafka.confluent.hfl.dev/v1alpha1` `KafkaClientQuota` | `confluent_kafka_client_quota` | crud | `GET /kafka-quotas/v1/client-quotas/{id}` |
| `kafka.confluent.hfl.dev/v1alpha1` `KafkaCluster` | `confluent_kafka_cluster` | crud | `GET /cmk/v2/clusters/{id}` |
| `kafka.confluent.hfl.dev/v1alpha1` `KafkaClusterConfig` | `confluent_kafka_cluster_config` | upsert | `GET /kafka/v3/clusters/{cluster_id}/broker-configs/{name}` |
| `kafka.confluent.hfl.dev/v1alpha1` `KafkaClusterLink` | `confluent_cluster_link` | upsert | `GET /kafka/v3/clusters/{cluster_id}/links/{link_name}` |
| `kafka.confluent.hfl.dev/v1alpha1` `KafkaClusterLinkConfig` | none | upsert | `GET /kafka/v3/clusters/{cluster_id}/links/{link_name}/configs/{config_name}` |
| `kafka.confluent.hfl.dev/v1alpha1` `KafkaGroupConfig` | | upsert | `GET /kafka/v3/clusters/{cluster_id}/groups/{group_id}/configs/{name}` |
| `kafka.confluent.hfl.dev/v1alpha1` `KafkaMirrorTopic` | `confluent_kafka_mirror_topic` | crud | `GET /kafka/v3/clusters/{cluster_id}/links/{link_name}/mirrors/{mirror_topic_name}` |
| `kafka.confluent.hfl.dev/v1alpha1` `KafkaTopicConfig` | | upsert | `GET /kafka/v3/clusters/{cluster_id}/topics/{topic_name}/configs/{name}` |
| `ksql.confluent.hfl.dev/v1alpha1` `KsqlCluster` | `confluent_ksql_cluster` | crud | `GET /ksqldbcm/v2/clusters/{id}` |
| `network.confluent.hfl.dev/v1alpha1` `Network` | `confluent_network` | crud | `GET /networking/v1/networks/{id}` |
| `network.confluent.hfl.dev/v1alpha1` `NetworkLinkEndpoint` | `confluent_network_link_endpoint` | crud | `GET /networking/v1/network-link-endpoints/{id}` |
| `network.confluent.hfl.dev/v1alpha1` `NetworkLinkService` | `confluent_network_link_service` | crud | `GET /networking/v1/network-link-services/{id}` |
| `notifications.confluent.hfl.dev/v1alpha1` `NotificationsIntegration` | `confluent_notifications_integration` | crud | `GET /notifications/v1/integrations/{id}` |
| `notifications.confluent.hfl.dev/v1alpha1` `NotificationsResourcePreference` | `confluent_notifications_resource_preference` | crud | `GET /notifications/v1/resource-preferences/{id}` |
| `notifications.confluent.hfl.dev/v1alpha1` `NotificationsResourceSubscription` | `confluent_notifications_resource_subscription` | crud | `GET /notifications/v1/resource-subscriptions/{id}` |
| `notifications.confluent.hfl.dev/v1alpha1` `NotificationsSubscription` | `confluent_notifications_subscription` | crud | `GET /notifications/v1/subscriptions/{id}` |
| `organization.confluent.hfl.dev/v1alpha1` `OrganizationConfiguration` | none | settings | `GET /org/v2/organizations/{id}` |
| `peering.confluent.hfl.dev/v1alpha1` `Peering` | `confluent_peering` | crud | `GET /networking/v1/peerings/{id}` |
| `plugin.confluent.hfl.dev/v1alpha1` `Plugin` | `confluent_plugin` | crud | `GET /ccpm/v1/plugins/{id}` |
| `private.confluent.hfl.dev/v1alpha1` `PrivateLinkAccess` | `confluent_private_link_access` | crud | `GET /networking/v1/private-link-accesses/{id}` |
| `private.confluent.hfl.dev/v1alpha1` `PrivateLinkAttachment` | `confluent_private_link_attachment` | crud | `GET /networking/v1/private-link-attachments/{id}` |
| `private.confluent.hfl.dev/v1alpha1` `PrivateLinkAttachmentConnection` | `confluent_private_link_attachment_connection` | crud | `GET /networking/v1/private-link-attachment-connections/{id}` |
| `provider.confluent.hfl.dev/v1alpha1` `ProviderIntegration` | `confluent_provider_integration` | crud | `GET /pim/v1/integrations/{id}` |
| `provider.confluent.hfl.dev/v1alpha1` `ProviderIntegrationV2` | `confluent_provider_integration_authorization`, `confluent_provider_integration_setup` | crud | `GET /pim/v2/integrations/{id}` |
| `role.confluent.hfl.dev/v1alpha1` `RoleBinding` | `confluent_role_binding` | crud | `GET /iam/v2/role-bindings/{id}` |
| `rtce.confluent.hfl.dev/v1alpha1` `RtceTopic` | `confluent_rtce_topic` | crud | `GET /rtce/v1/rtce-topics/{topic_name}` |
| `schema.confluent.hfl.dev/v1alpha1` `SchemaRegistryClusterConfig` | `confluent_schema_registry_cluster_config` | upsert | `GET /config` |
| `schema.confluent.hfl.dev/v1alpha1` `SchemaRegistryClusterMode` | `confluent_schema_registry_cluster_mode` | settings | `GET /mode` |
| `schema.confluent.hfl.dev/v1alpha1` `SchemaRegistryDek` | `confluent_schema_registry_dek` | crud | `GET /dek-registry/v1/keks/{name}/deks/{subject}` |
| `schema.confluent.hfl.dev/v1alpha1` `SchemaRegistryKek` | `confluent_schema_registry_kek` | crud | `GET /dek-registry/v1/keks/{name}` |
| `scim.confluent.hfl.dev/v1alpha1` `ScimUser` | none | crud | `GET /scim/v2/sso/{connection_name}/Users/{id}` |
| `service.confluent.hfl.dev/v1alpha1` `ServiceAccount` | `confluent_service_account` | crud | `GET /iam/v2/service-accounts/{id}` |
| `stream.confluent.hfl.dev/v1alpha1` `StreamShare` | none | crud | `GET /cdx/v1/provider-shares/{id}` |
| `stream.confluent.hfl.dev/v1alpha1` `StreamShareOptIn` | none | settings | `GET /cdx/v1/opt-in` |
| `stream.confluent.hfl.dev/v1alpha1` `StreamSharedResource` | none | settings | `GET /cdx/v1/provider-shared-resources/{id}` |
| `subject.confluent.hfl.dev/v1alpha1` `SubjectConfig` | `confluent_subject_config` | upsert | `GET /config/{subject}` |
| `subject.confluent.hfl.dev/v1alpha1` `SubjectMode` | `confluent_subject_mode` | upsert | `GET /mode/{subject}` |
| `switchover.confluent.hfl.dev/v1alpha1` `SwitchoverEndpoint` | `confluent_switchover_endpoint` | crud | `GET /switchover/v1/switchover-endpoints/{id}` |
| `switchover.confluent.hfl.dev/v1alpha1` `SwitchoverPair` | `confluent_switchover_pair` | crud | `GET /switchover/v1/switchover-pairs/{id}` |
| `tableflow.confluent.hfl.dev/v1alpha1` `TableflowTopic` | `confluent_tableflow_topic` | crud | `GET /tableflow/v1/tableflow-topics/{display_name}` |
| `tag.confluent.hfl.dev/v1alpha1` `Tag` | `confluent_tag` | crud | `GET /catalog/v1/types/tagdefs/{tagName}` |
| `tag.confluent.hfl.dev/v1alpha1` `TagBinding` | `confluent_tag_binding` | crud | `GET /catalog/v1/entity/type/{typeName}/name/{qualifiedName}/tags` |
| `transit.confluent.hfl.dev/v1alpha1` `TransitGatewayAttachment` | `confluent_transit_gateway_attachment` | crud | `GET /networking/v1/transit-gateway-attachments/{id}` |
| `usm.confluent.hfl.dev/v1alpha1` `UsmConnectCluster` | | crud | `GET /usm/v1/connect-clusters/{id}` |
| `usm.confluent.hfl.dev/v1alpha1` `UsmConnectClusterManagementMode` | none | settings | `GET /usm/v1/connect-clusters/{id}/management-mode` |
| `usm.confluent.hfl.dev/v1alpha1` `UsmConnector` | none | upsert | `GET /usm/v1/connect-clusters/{connect_cluster_id}/connectors/{connector_name}` |
| `usm.confluent.hfl.dev/v1alpha1` `UsmKafkaCluster` | | crud | `GET /usm/v1/kafka-clusters/{id}` |

### Unified Stream Manager registrations

`UsmKafkaCluster` registers an existing Confluent Platform Kafka cluster in a
Confluent Cloud environment. `UsmConnectCluster` registers a self-managed
Connect cluster and takes its metadata Kafka cluster ID in `kafka_cluster_id`.
Set `environment.id` on either kind. Both use the Confluent Cloud control-plane
`Connection`. Deleting these objects deregisters the clusters from Unified
Stream Manager. The clusters and their agents run independently.

## Data-plane kinds

These kinds call an endpoint other than api.confluent.cloud, with that
endpoint's own API key. Make a second Connection (and Secret, with
`apiKey` and `apiSecret`) for each endpoint, and name it in each object's
`spec.connectionRef.name`:

| Kinds | Connection `baseURL` | Secret's `apiKey` / `apiSecret` |
| --- | --- | --- |
| `SchemaRegistryClusterConfig`, `SchemaRegistryClusterMode`, `SubjectConfig`, `SubjectMode`, `SchemaRegistryKek`, `SchemaRegistryDek` | the Schema Registry cluster's REST endpoint, `https://psrc-xxxxx.<region>.<cloud>.confluent.cloud` | a Schema Registry API key (an API key whose resource is the Schema Registry cluster) |
| `Tag`, `BusinessMetadata`, `TagBinding`, `BusinessMetadataBinding`, `CatalogEntityAttributes` (Stream Catalog, `/catalog/v1`) | the same Schema Registry endpoint | the same Schema Registry API key |
| `KafkaClusterConfig`, `KafkaAcl`, `KafkaClusterLink`, `KafkaClusterLinkConfig`, `KafkaGroupConfig`, `KafkaMirrorTopic`, `KafkaTopicConfig` | the Kafka cluster's REST endpoint, `https://pkc-xxxxx.<region>.<cloud>.confluent.cloud:443` | a Kafka API key for that cluster |
| `FlinkStatement`, `FlinkMaterializedTable`, `FlinkConnection`, `FlinkAgent`, `FlinkAgentTool` (Flink SQL, `/sql/v1`) | the region's Flink endpoint, `https://flink.<region>.<cloud>.confluent.cloud` | a Flink API key for the environment and region |

```yaml
apiVersion: core.confluent.hfl.dev/v1alpha1
kind: Connection
metadata:
  name: schema-registry
  namespace: team-a
spec:
  baseURL: https://psrc-xxxxx.us-east-2.aws.confluent.cloud
  secretRef:
    name: schema-registry-credentials   # apiKey, apiSecret: a Schema Registry API key
---
apiVersion: subject.confluent.hfl.dev/v1alpha1
kind: SubjectConfig
metadata:
  name: orders-value
  namespace: team-a
spec:
  connectionRef:
    name: schema-registry
  subject: orders-value
  compatibility: BACKWARD
```

Cluster-scoped paths carry the cluster in the URL: `KafkaClusterConfig`,
`KafkaGroupConfig`, `KafkaTopicConfig`, `KafkaClusterLink`,
`KafkaMirrorTopic` and `KafkaAcl` take
`spec.clusterID` (`lkc-...`) as well as the Connection for that cluster's
endpoint.

A few behave differently from their Terraform resources:

- `KafkaClusterConfig` is one broker setting per object (`spec.name`,
  `spec.value`); Terraform's `confluent_kafka_cluster_config` sets a map
  of them at once. Deleting the object resets the setting to its default.
- `SchemaRegistryClusterConfig` and `SubjectConfig` take `compatibility`
  and read it back as `compatibilityLevel`, so a change made outside
  Kubernetes to it is not seen as drift; it is sent whenever the spec
  changes. Deleting a `SchemaRegistryClusterConfig` resets the registry's
  config (`DELETE /config`), where Terraform leaves it as it is.
- `Tag` and `BusinessMetadata` cannot be updated in place (the API updates
  them with a PUT of a list on the collection); a changed spec is reported
  as drift.
- `KafkaAcl` is a link: made by `POST .../acls`, found in the cluster's
  list, and deleted by `DELETE .../acls` with its seven fields in the query
  (which deletes every ACL that matches them, as Terraform's delete does).
- `TagBinding` and `BusinessMetadataBinding` name their entity by
  `spec.entityType` and `spec.entityName` and their tag or business
  metadata by `spec.typeName`, the create body's own fields, which also
  fill the read's and delete's path. A `BusinessMetadataBinding`'s
  attributes change by a `PUT` of the list.
- `SwitchoverPair` and `SwitchoverEndpoint` take the environment's ID in
  `spec.environment` (sent as `?environment=` on every call but the create,
  never in the body), beside the CRNs the body carries.
- `ProviderIntegrationV2` stands in for both
  `confluent_provider_integration_setup` (its create) and
  `confluent_provider_integration_authorization` (an update of
  `spec.config`).

`KafkaMirrorTopic` is made on its cluster link and deleted as the topic it
is (`DELETE .../topics/{name}`, the name its read answers). Its
`mirror_status` is read, not managed: pausing, resuming, promoting or
failing it over (Terraform's `status`) is not done.

### Connectors, cluster links and role bindings

A `Connector` is one fully managed or custom connector. `spec.config` holds
its settings as strings, and the secret ones go in a Secret, as a JSON object:

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: orders-to-gcs
  namespace: team-a
stringData:
  config: '{"kafka.api.key": "...", "kafka.api.secret": "...", "gcs.credentials.config": "..."}'
---
apiVersion: connect.confluent.hfl.dev/v1alpha1
kind: Connector
metadata:
  name: orders-to-gcs
  namespace: team-a
spec:
  environmentID: env-123
  kafkaClusterID: lkc-123
  connectorName: orders-to-gcs
  config:
    connector.class: GcsSink
    topics: orders
    tasks.max: "1"
  secretRefs:
    secret_config: {name: orders-to-gcs, key: config}
```

The connector is written again when the spec or the Secret changes. The API
answers a secret setting as asterisks, so a change made elsewhere to one is
not seen. Whatever is in `secret_config` is hidden in the status, also where a
custom connector's plugin does not say that it is secret. Deleting the object deletes the connector, and with it the offsets
it had reached. Pausing and resuming are not done.

`UsmConnector` is the same for a Connect cluster of your own that is
registered with Unified Stream Manager, an Early Access API. It takes no
secret values: give a reference that the worker resolves.

`KafkaClusterLink` makes the link, with its credentials in
`spec.secret_configs` in the same form. The API does not answer a link's
settings with the link. To have one kept in step, use a
`KafkaClusterLinkConfig` for it and leave it out of the link.

A connector or a link of the same name that exists already is taken over, not
refused.

A `RoleBinding` cannot be changed in place, as in Terraform. Delete the object
and make another.

### Kafka group and topic settings

`KafkaGroupConfig` and `KafkaTopicConfig` each manage one configuration value
on an existing group or topic. Use the Kafka REST `Connection`. Deleting the
object clears the override through the Kafka API and restores the default. Give
each setting one owner. For example, omit `retention.ms` from a topic managed
elsewhere if a `KafkaTopicConfig` owns it.

`KafkaClusterLinkConfig` does the same for one setting of an existing cluster
link. Leave credentials (such as `sasl.jaas.config`) on the link: the API does
not read a sensitive setting back, so this kind would write it again on every
resync.

### Organization settings

`OrganizationConfiguration` (name, just-in-time and SCIM provisioning),
`ApiKeyOrganizationConfiguration` (API key expiry and retention) and
`StreamShareOptIn` (Stream Sharing on or off) each change the whole
organization. Keep one object of each per organization. Deleting the object
leaves the setting as it is.

### Stream Sharing

`StreamShare` invites one consumer, by email, to read the topics in
`spec.resources`, which Confluent requires (the CRD does not check it, because a
read never answers it). Creating the object sends the invitation; deleting it
revokes the share. A share cannot be changed in place: a changed spec is
reported as drift until the object is deleted and made again.

**Revoke a share by deleting its object.** If someone revokes it in Confluent
Cloud instead, the controller sees it missing, creates it again and sends a new
invitation, as it does for any object removed outside Kubernetes.

`StreamSharedResource` sets how a share is presented to its consumers (its
name, description and contact). The share makes it, and deleting the object
leaves it as it is.

### SCIM users

`ScimUser` is one user of an SSO connection. Use it only where no identity
provider provisions that connection's users: the two would undo each other.
Deleting the object removes the user from the organization.

### Streaming Agents and custom code logs

`FlinkAgent` and `FlinkAgentTool` are Preview APIs, and `CustomCodeLogging`
(the Kafka topic that receives custom connector and Flink UDF logs) is Early
Access: Confluent can change them, and an organization may need them turned
on. A `FlinkAgentTool` cannot be updated in place, so a changed spec is
reported as drift.

`UsmConnectClusterManagementMode` sets who manages a registered Connect
cluster's connectors. Deleting it leaves the mode as it is.

## Not covered

<!-- BEGIN generated: not covered (krmgen.py, from vendor.yaml hardBlocks and draftNotes) -->
1 of the 67 Terraform gap types have no kind: 1 is not built (`hardBlocks` in `hack/gen/vendor.yaml`).

| Terraform | Status | Why |
| --- | --- | --- |
| `confluent_tf_importer` | not built | Not an API resource: it reads existing resources and writes Terraform configuration and state for them, on the machine running Terraform. |
<!-- END generated: not covered -->

`FlinkConnection`'s credentials are `spec.spec.auth_data.data`, a JSON
string of the connection type's secret keys (`{"API_KEY": "..."}`), never
read back: keep it in a Secret and name it with
`secretRefs: {"spec.auth_data.data": {name, key}}`, beside
`spec.auth_data.kind: PlaintextProvider`. Only the credentials can be
changed, as Terraform's update allows.

`CatalogEntityAttributes` sets attributes of an entity the Stream Catalog
has, named by `spec.typeName` and `spec.attributes.qualifiedName`.
Deleting the object leaves them as they are; Terraform's destroy writes
each as `""`, which the spec can do first.

## For agents (MCP)

`cmd/mcp` serves this repository's kinds over the Model Context Protocol
(stdio), from `types.yaml`, `config/crds` and the live tests' records.
`.mcp.json` registers it, so an agent session opened in this repository
has it without setup. Elsewhere, run it from the repository root:

```sh
go run ./cmd/mcp
```

Its tools: `list_kinds`, `find_kinds_for_terraform`, `describe_kind` (every
field, the REST calls, the live record), `example` (the live-tested spec
where there is one), `validate_manifest` (the CRD schema, as the API server
checks it) and `plan_on_fake` (the controller run against the fake API,
with every REST call it makes). Nothing it does reaches the real API.
krm-rest-runtime's README ("For agents") has the details.

## Regenerate

```sh
hack/gen/generate.sh   # needs python3 + pyyaml, and krm-rest-runtime beside this repo
go test ./...
```
