package provider

import "github.com/hashicorp/terraform-plugin-framework/resource"

// The kinds of KCM as code, as Terraform resources. Attributes are snake_case; their place in the spec of the
// document is in path.

func p(keys ...string) []string { return keys }

const deletionPolicyDoc = "`Retain` (default): when the resource is destroyed, the object stays in KCM and is no " +
	"longer managed. `Delete`: it is deleted, when the provider has `allow_destroy = true`."

func deletionPolicy() field {
	return field{attr: "deletion_policy", path: p("deletionPolicy"), kind: stringField, description: deletionPolicyDoc}
}

// skipTLSVerification: KCM 1.11.0 and later. KCM writes it in the spec only when it is true.
func skipTLSVerification(object string) field {
	return field{attr: "skip_tls_verification", path: p("skipTlsVerification"), kind: boolField, absentIsFalse: true,
		description: "Whether KCM accepts any certificate and host name on the HTTPS URLs of the " + object + " (KCM 1.11.0 or later). " +
			"The traffic stays encrypted but the server is not authenticated: keep it for test environments, and for a private CA " +
			"add the CA in KCM (Settings > System > Trust Certificates) instead. An existing " + object + " keeps its setting while " +
			"this is not set."}
}

// The Kafka cluster of a child object is referenced by names (`cluster`) or by uid (`cluster_uid`): the uid does not
// change when the cluster or its environment is renamed, and ties the order of the changes (the cluster first) to the
// resource that gives it.
func clusterRef() field {
	return field{attr: "cluster", path: p("cluster"), kind: stringField, forceNew: true, scopePath: true, ref: true, refAlt: "cluster_uid",
		description: "Kafka cluster, as `/groups/{group}/clusters/{cluster}` (names percent-encoded). Exactly one of `cluster` " +
			"and `cluster_uid` is set."}
}

func clusterUIDRef() field {
	return field{attr: "cluster_uid", path: p("clusterUid"), kind: stringField, forceNew: true, ref: true, uidRef: true, refAlt: "cluster",
		description: "Uid of the Kafka cluster (`kcm_kafka_cluster.<name>.uid`, or the `kcm_kafka_cluster` data source). It " +
			"does not change when the cluster or its environment is renamed. Exactly one of `cluster` and `cluster_uid` is set."}
}

// childClusterAlternatives are the attributes of the objects that belong to a Kafka cluster.
var childClusterAlternatives = [][2]string{{"cluster", "cluster_uid"}}

var kinds = []*kindResource{
	{
		typeName: "role_group", kind: "RoleGroup",
		description: "A role group of KCM (access as code, every edition). `name` is the role group.",
		fields: []field{
			{attr: "description", path: p("description"), kind: stringField, description: "Free text description."},
			{attr: "enabled", path: p("enabled"), kind: boolField, description: "Whether the role group gives its grants."},
			{attr: "members", path: p("members"), kind: stringSetField, description: "Users that are members of the role group (existing users, by login or email). Memberships that come from SSO are not listed."},
		},
	},
	{
		typeName: "service_account", kind: "ServiceAccount",
		description: "A service account of KCM (access as code). `name` is the service account; its tokens are created in KCM.",
		fields: []field{
			{attr: "description", path: p("description"), kind: stringField, description: "Free text description."},
			{attr: "enabled", path: p("enabled"), kind: boolField, description: "Whether the service account is enabled. When disabled, its tokens stop working."},
		},
	},
	{
		typeName: "role_binding", kind: "RoleBinding",
		description: "A grant of KCM (access as code): a role on a scope, or operations on the resources matching a pattern.",
		fields: []field{
			{attr: "subject_kind", path: p("subject", "kind"), kind: stringField, required: true, description: "`User`, `ServiceAccount` or `RoleGroup`."},
			{attr: "subject_name", path: p("subject", "name"), kind: stringField, required: true, description: "Name of the subject."},
			{attr: "scope", path: p("scope"), kind: stringField, required: true, scopePath: true, description: "Scope, e.g. `/groups/prod/clusters/payments` or `/groups/prod/clusters/payments/topics/payments.`."},
			{attr: "role", path: p("role"), kind: stringField, description: "`viewer`, `editor` or `admin` (scopes of a KCM group, a cluster, a Connect cluster, a ksqlDB endpoint)."},
			{attr: "operations", path: p("operations"), kind: stringSetField, description: "Operations of a pattern grant, upper case (e.g. `READ`, `WRITE`, `DESCRIBE`)."},
			{attr: "pattern_type", path: p("patternType"), kind: stringField, description: "`LITERAL` (default) or `PREFIXED`."},
			{attr: "enabled", path: p("enabled"), kind: boolField, description: "Whether the grant applies."},
			{attr: "description", path: p("description"), kind: stringField, description: "Free text description."},
		},
	},
	{
		typeName: "group", kind: "KcmGroup", hasUID: true,
		description: "A KCM group, an environment (Team and Enterprise editions). `uid` is its stable identifier, which " +
			"`kcm_kafka_cluster` takes as `environment_uid`.",
		fields: []field{
			{attr: "display_name", path: p("name"), kind: stringField, description: "Name of the group in KCM (default: `name`); renaming it renames the group."},
			{attr: "color", path: p("color"), kind: stringField, description: "Color of the group, e.g. `#d32f2f`."},
			deletionPolicy(),
		},
	},
	{
		typeName: "kafka_cluster", kind: "KafkaCluster", hasUID: true,
		alternatives: [][2]string{{"group", "environment_uid"}},
		description: "A Kafka cluster of KCM (Team and Enterprise editions). Only the attributes set are managed; secrets " +
			"are names of files of the secrets directory of KCM (`KCM_IAC_SECRETS_DIR`), never values.",
		fields: []field{
			{attr: "group", path: p("group"), kind: stringField, forceNew: true, ref: true, refAlt: "environment_uid",
				description: "Name of the KCM group (the environment) of the cluster. Exactly one of `group` and `environment_uid` is set."},
			{attr: "environment_uid", path: p("environmentUid"), kind: stringField, forceNew: true, ref: true, uidRef: true, refAlt: "group",
				description: "Uid of the KCM group (the environment) of the cluster (`kcm_group.<name>.uid`, or the `kcm_environment` " +
					"data source). It does not change when the environment is renamed. Exactly one of `group` and `environment_uid` is set."},
			{attr: "display_name", path: p("name"), kind: stringField, description: "Name of the cluster in KCM (default: `name`)."},
			{attr: "bootstrap_servers", path: p("bootstrapServers"), kind: stringField, description: "Bootstrap servers, as a comma separated list of `host:port`."},
			{attr: "security_protocol", path: p("securityProtocol"), kind: stringField, description: "`PLAINTEXT`, `SSL`, `SASL_PLAINTEXT` or `SASL_SSL`."},
			{attr: "sasl_mechanism", path: p("saslMechanism"), kind: stringField, description: "SASL mechanism, e.g. `PLAIN` or `SCRAM-SHA-512`."},
			{attr: "sasl_username", path: p("sasl", "username"), kind: stringField, description: "SASL user name."},
			{attr: "sasl_password_file", path: p("sasl", "passwordFrom"), kind: secretFileField, description: "File of the secrets directory holding the SASL password."},
			{attr: "ssl_truststore_file", path: p("sslTruststoreFrom"), kind: secretFileField, description: "Truststore file of the secrets directory (a new content in the same file is applied by the next apply)."},
			{attr: "ssl_truststore_password_file", path: p("sslTruststorePasswordFrom"), kind: secretFileField, description: "File of the secrets directory holding the truststore password."},
			{attr: "ssl_truststore_type", path: p("sslTruststoreType"), kind: stringField, description: "Format of the truststore: `JKS` (default), `PKCS12` or `PEM` (a bundle of PEM certificates, without password). Cannot be combined with `ssl.truststore.type` in `other_configs`."},
			{attr: "verify_broker_host_name", path: p("verifyBrokerHostName"), kind: boolField, description: "Whether the Kafka clients check that the broker certificates match the broker host names. A new cluster checks them unless this is `false`; an existing cluster keeps its setting while this is not set. Confluent Cloud clusters always check them."},
			{attr: "kerberos_service_name", path: p("kerberosServiceName"), kind: stringField, description: "Kerberos service name (`sasl.kerberos.service.name`)."},
			{attr: "other_configs", path: p("otherConfigs"), kind: stringMapField, description: "Other Kafka client configurations, as a map. Never put a secret here."},
			{attr: "metrics_enabled", path: p("metricsEnabled"), kind: boolField, description: "Whether KCM collects the metrics of the cluster."},
			{attr: "consumer_group_prefix", path: p("consumerGroupPrefix"), kind: stringField, description: "Prefix of the consumer group ids that KCM uses on the cluster."},
			deletionPolicy(),
		},
	},
	{
		typeName: "schema_registry", hasUID: true, alternatives: childClusterAlternatives, kind: "SchemaRegistry",
		description: "A Schema Registry of a Kafka cluster in KCM (Team and Enterprise editions).",
		fields: []field{
			clusterRef(),
			clusterUIDRef(),
			{attr: "display_name", path: p("name"), kind: stringField, description: "Name in KCM (default: `name`)."},
			{attr: "url", path: p("url"), kind: stringField, description: "URL of the registry."},
			{attr: "auth_username", path: p("auth", "username"), kind: stringField, description: "User name (basic authentication)."},
			{attr: "auth_password_file", path: p("auth", "passwordFrom"), kind: secretFileField, description: "File of the secrets directory holding the password."},
			{attr: "default_registry", path: p("defaultRegistry"), kind: boolField, description: "Whether this is the default Schema Registry of the cluster. A cluster has one default registry (KCM 2.0.0 or later). Left out, a new registry becomes the default only when the cluster has none, and an existing one keeps its state; `true` makes this registry the default and removes it from the previous one (refused when another source manages that one); `false` never makes it the default. Set `true` on one registry of a cluster only: Terraform applies each resource on its own, so two registries that both say `true` take the default from each other at every apply."},
			{attr: "activated", path: p("activated"), kind: boolField, description: "Whether KCM uses the registry."},
			skipTLSVerification("registry"),
			deletionPolicy(),
		},
	},
	{
		typeName: "kafka_connect", hasUID: true, alternatives: childClusterAlternatives, kind: "KafkaConnect",
		description: "A Kafka Connect cluster of a Kafka cluster in KCM (Team and Enterprise editions).",
		fields: []field{
			clusterRef(),
			clusterUIDRef(),
			{attr: "display_name", path: p("name"), kind: stringField, description: "Name in KCM (default: `name`)."},
			{attr: "url", path: p("url"), kind: stringField, description: "URL of the Connect REST API."},
			{attr: "basic_auth_username", path: p("basicAuth", "username"), kind: stringField, description: "User name (basic authentication)."},
			{attr: "basic_auth_password_file", path: p("basicAuth", "passwordFrom"), kind: secretFileField, description: "File of the secrets directory holding the password."},
			{attr: "config_topic", path: p("configTopic"), kind: stringField, description: "Name of the topic where Connect stores the connector configurations."},
			{attr: "status_topic", path: p("statusTopic"), kind: stringField, description: "Name of the topic where Connect stores the connector status."},
			{attr: "offset_topic", path: p("offsetTopic"), kind: stringField, description: "Name of the topic where Connect stores the source connector offsets."},
			{attr: "activated", path: p("activated"), kind: boolField, description: "Whether KCM uses the Connect cluster."},
			skipTLSVerification("Connect cluster"),
			deletionPolicy(),
		},
	},
	{
		typeName: "ksql_endpoint", hasUID: true, alternatives: childClusterAlternatives, kind: "KsqlEndpoint",
		description: "A ksqlDB endpoint of a Kafka cluster in KCM (Team and Enterprise editions).",
		fields: []field{
			clusterRef(),
			clusterUIDRef(),
			{attr: "display_name", path: p("name"), kind: stringField, description: "Name in KCM (default: `name`)."},
			{attr: "base_url", path: p("baseUrl"), kind: stringField, description: "URL of the ksqlDB server."},
			{attr: "auth_type", path: p("authType"), kind: stringField, description: "`NONE`, `BASIC`, `BEARER` or `SSL`."},
			{attr: "basic_username", path: p("basic", "username"), kind: stringField, description: "User name (BASIC)."},
			{attr: "basic_password_file", path: p("basic", "passwordFrom"), kind: secretFileField, description: "File of the secrets directory holding the password (BASIC)."},
			{attr: "bearer_token_file", path: p("bearerTokenFrom"), kind: secretFileField, description: "File of the secrets directory holding the token (BEARER)."},
			{attr: "enabled", path: p("enabled"), kind: boolField, description: "Whether KCM uses the endpoint."},
			{attr: "allow_writes", path: p("allowWrites"), kind: boolField, description: "Whether statements that write are allowed."},
			{attr: "tls_verify_hostname", path: p("tlsVerifyHostname"), kind: boolField, description: "Whether the TLS host name is verified."},
			{attr: "connect_timeout_ms", path: p("connectTimeoutMs"), kind: intField, description: "Connection timeout, in milliseconds."},
			{attr: "read_timeout_ms", path: p("readTimeoutMs"), kind: intField, description: "Read timeout, in milliseconds."},
			deletionPolicy(),
		},
	},
	{
		typeName: "topic", alternatives: childClusterAlternatives, kind: "Topic",
		description: "A Kafka topic managed through KCM (Team and Enterprise editions). Partitions can only grow; only the " +
			"configurations set are managed, one removed goes back to its default.",
		fields: []field{
			clusterRef(),
			clusterUIDRef(),
			{attr: "topic_name", path: p("name"), kind: stringField, forceNew: true, description: "Name of the topic (default: `name`)."},
			{attr: "partitions", path: p("partitions"), kind: intField, description: "Number of partitions (can only grow)."},
			{attr: "replication_factor", path: p("replicationFactor"), kind: intField, forceNew: true, description: "Replication factor, at creation."},
			{attr: "configs", path: p("configs"), kind: stringMapField, description: "Topic configurations, e.g. `retention.ms`."},
			deletionPolicy(),
		},
	},
	{
		typeName: "topic_metadata", alternatives: childClusterAlternatives, kind: "TopicMetadata",
		description: "The governance metadata KCM keeps for a topic (Team and Enterprise editions, KCM_METADATA module): " +
			"description, tags, labels, classification, ownership, SLA, lifecycle, contract, producers, consumers. The " +
			"metadata is the whole `spec_json`: a section left out is cleared.",
		fields: []field{
			clusterRef(),
			clusterUIDRef(),
			{attr: "topic", path: p("topic"), kind: stringField, forceNew: true, description: "Name of the topic (default: `name`)."},
			{attr: "spec_json", path: p("spec"), kind: jsonField, required: true,
				description: "The metadata as a JSON object (`jsonencode({...})`), the fields of the TopicMetadata spec: " +
					"`description`, `tags`, `labels`, `classification` (required), `ownership`, `sla`, `lifecycle`, `contract`, `producers`, `consumers`."},
		},
	},
}

// resources returns a constructor per kind, as the provider wants them.
func resources() []func() resource.Resource {
	constructors := make([]func() resource.Resource, 0, len(kinds))
	for _, k := range kinds {
		definition := k
		constructors = append(constructors, func() resource.Resource {
			copied := *definition
			return &copied
		})
	}
	return constructors
}
