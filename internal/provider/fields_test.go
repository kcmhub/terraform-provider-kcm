package provider

import (
	"github.com/kcmhub/terraform-provider-kcm/internal/client"

	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func kindByType(t *testing.T, typeName string) *kindResource {
	for _, k := range kinds {
		if k.typeName == typeName {
			copied := *k
			return &copied
		}
	}
	t.Fatalf("no kind %s", typeName)
	return nil
}

func TestPathsOfTheSpec(t *testing.T) {
	spec := map[string]interface{}{}
	setPath(spec, []string{"sasl", "passwordFrom"}, map[string]interface{}{"file": "x"})
	setPath(spec, []string{"sasl", "username"}, "kcm")
	value, ok := getPath(spec, []string{"sasl", "username"})
	if !ok || value != "kcm" {
		t.Errorf("got %v", value)
	}
	if _, ok := getPath(spec, []string{"sasl", "missing"}); ok {
		t.Error("missing path found")
	}
}

func TestJSONOfLeavesTheOtherFieldsOut(t *testing.T) {
	metadata := kindByType(t, "topic_metadata")
	got := jsonOf(metadata.fields, map[string]interface{}{
		"cluster": "/groups/prod/clusters/payments", "topic": "orders",
		"tags": []interface{}{"pii"}, "description": "Orders",
	})
	if got != `{"description":"Orders","tags":["pii"]}` {
		t.Errorf("got %s", got)
	}
}

func TestEveryKindHasAValidSchema(t *testing.T) {
	ctx := context.Background()
	seen := map[string]bool{}
	for _, constructor := range resources() {
		r := constructor()
		var meta resource.MetadataResponse
		r.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "kcm"}, &meta)
		if seen[meta.TypeName] {
			t.Errorf("duplicate resource %s", meta.TypeName)
		}
		seen[meta.TypeName] = true
		var resp resource.SchemaResponse
		r.Schema(ctx, resource.SchemaRequest{}, &resp)
		if resp.Diagnostics.HasError() {
			t.Errorf("%s: %v", meta.TypeName, resp.Diagnostics)
		}
		if diags := resp.Schema.ValidateImplementation(ctx); diags.HasError() {
			t.Errorf("%s: %v", meta.TypeName, diags)
		}
	}
	for _, expected := range []string{"kcm_role_group", "kcm_service_account", "kcm_role_binding", "kcm_group", "kcm_kafka_cluster",
		"kcm_schema_registry", "kcm_kafka_connect", "kcm_ksql_endpoint", "kcm_topic", "kcm_topic_metadata"} {
		if !seen[expected] {
			t.Errorf("missing resource %s", expected)
		}
	}
	var p provider.SchemaResponse
	New("test")().Schema(ctx, provider.SchemaRequest{}, &p)
	if p.Diagnostics.HasError() {
		t.Error(p.Diagnostics)
	}
}

// plan of a resource built from attribute values.
func planOf(t *testing.T, r *kindResource, values map[string]tftypes.Value) tfsdk.Plan {
	ctx := context.Background()
	var resp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &resp)
	objectType := resp.Schema.Type().TerraformType(ctx).(tftypes.Object)
	all := map[string]tftypes.Value{}
	for name, attrType := range objectType.AttributeTypes {
		if v, ok := values[name]; ok {
			all[name] = v
		} else {
			all[name] = tftypes.NewValue(attrType, nil)
		}
	}
	return tfsdk.Plan{Schema: resp.Schema, Raw: tftypes.NewValue(objectType, all)}
}

func TestADocumentHoldsTheSetAttributesAndSecretReferences(t *testing.T) {
	cluster := kindByType(t, "kafka_cluster")
	plan := planOf(t, cluster, map[string]tftypes.Value{
		"name":                    tftypes.NewValue(tftypes.String, "prod-payments"),
		"group":                   tftypes.NewValue(tftypes.String, "prod"),
		"bootstrap_servers":       tftypes.NewValue(tftypes.String, "b1:9093"),
		"sasl_username":           tftypes.NewValue(tftypes.String, "kcm"),
		"sasl_password_file":      tftypes.NewValue(tftypes.String, "payments-sasl"),
		"metrics_enabled":         tftypes.NewValue(tftypes.Bool, true),
		"ssl_truststore_type":     tftypes.NewValue(tftypes.String, "PEM"),
		"verify_broker_host_name": tftypes.NewValue(tftypes.Bool, false),
		"other_configs": tftypes.NewValue(tftypes.Map{ElementType: tftypes.String},
			map[string]tftypes.Value{"client.dns.lookup": tftypes.NewValue(tftypes.String, "use_all_dns_ips")}),
		"consumer_group_prefix": tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
	})

	doc, diags := cluster.document(context.Background(), plan)
	if diags.HasError() {
		t.Fatal(diags)
	}
	if doc.Kind != "KafkaCluster" || doc.Metadata.Name != "prod-payments" {
		t.Errorf("document %+v", doc)
	}
	sasl := doc.Spec["sasl"].(map[string]interface{})
	if sasl["username"] != "kcm" || sasl["passwordFrom"].(map[string]interface{})["file"] != "payments-sasl" {
		t.Errorf("sasl %v", sasl)
	}
	if doc.Spec["metricsEnabled"] != true || doc.Spec["otherConfigs"].(map[string]string)["client.dns.lookup"] != "use_all_dns_ips" {
		t.Errorf("spec %v", doc.Spec)
	}
	if doc.Spec["sslTruststoreType"] != "PEM" || doc.Spec["verifyBrokerHostName"] != false {
		t.Errorf("TLS options %v", doc.Spec)
	}
	if _, set := doc.Spec["consumerGroupPrefix"]; set {
		t.Error("an unknown attribute is left out")
	}
	if _, set := doc.Spec["securityProtocol"]; set {
		t.Error("a null attribute is left out")
	}
}

func TestTopicMetadataMergesItsJSON(t *testing.T) {
	metadata := kindByType(t, "topic_metadata")
	plan := planOf(t, metadata, map[string]tftypes.Value{
		"name":      tftypes.NewValue(tftypes.String, "orders"),
		"cluster":   tftypes.NewValue(tftypes.String, "/groups/prod/clusters/payments"),
		"spec_json": tftypes.NewValue(tftypes.String, `{"description":"Orders","classification":{"dataSensitivity":"INTERNAL"}}`),
	})
	doc, diags := metadata.document(context.Background(), plan)
	if diags.HasError() {
		t.Fatal(diags)
	}
	if doc.Spec["description"] != "Orders" || doc.Spec["cluster"] != "/groups/prod/clusters/payments" {
		t.Errorf("spec %v", doc.Spec)
	}
	if _, nested := doc.Spec["spec"]; nested {
		t.Error("the JSON is merged, not nested")
	}
}

func TestScopePathsAreComparedDecoded(t *testing.T) {
	if !sameScopePath("/groups/tf%20acc", "/groups/tf acc") || !sameScopePath("/groups/a", "/groups/a") {
		t.Fatal("percent-encoded and plain names are the same scope")
	}
	if sameScopePath("/groups/a", "/groups/b") || sameScopePath("/groups/a+b", "/groups/a b") {
		t.Fatal("different names are different scopes, a plus sign stays a plus sign")
	}
}

func TestASecretFileWhoseContentChangedIsFound(t *testing.T) {
	password := field{attr: "basic_auth_password_file", path: []string{"basicAuth", "passwordFrom"}, kind: secretFileField}
	token := field{attr: "bearer_token_file", path: []string{"bearerTokenFrom"}, kind: secretFileField}
	if secretDiffField(password) != "basicAuth.password" || secretDiffField(token) != "bearerToken" {
		t.Fatalf("diff fields: %s, %s", secretDiffField(password), secretDiffField(token))
	}
	plan := &client.Plan{Changes: []client.Change{
		{Action: "UPDATE", Kind: "KafkaConnect", Name: "c", Diff: []client.FieldChange{{Field: "basicAuth.password"}}},
		{Action: "UPDATE", Kind: "KafkaConnect", Name: "other", Diff: []client.FieldChange{{Field: "bearerToken"}}},
	}}
	changed := changedSecretFiles(plan, "KafkaConnect", "c", []field{password, token})
	if len(changed) != 1 || changed[0].attr != "basic_auth_password_file" {
		t.Fatalf("changed: %v", changed)
	}
}

// recorder keeps the values written by fromSpec.
type recorder map[string]interface{}

func (r recorder) SetAttribute(_ context.Context, p path.Path, val interface{}) diag.Diagnostics {
	r[p.String()] = val
	return nil
}

func TestSkipTLSVerificationIsSentAndReadBackAsFalseWhenKCMLeavesItOut(t *testing.T) {
	for _, typeName := range []string{"schema_registry", "kafka_connect"} {
		r := kindByType(t, typeName)
		plan := planOf(t, r, map[string]tftypes.Value{
			"name":                  tftypes.NewValue(tftypes.String, "sr"),
			"cluster":               tftypes.NewValue(tftypes.String, "/groups/test/clusters/payments"),
			"url":                   tftypes.NewValue(tftypes.String, "https://registry:8081"),
			"skip_tls_verification": tftypes.NewValue(tftypes.Bool, true),
		})
		doc, diags := r.document(context.Background(), plan)
		if diags.HasError() {
			t.Fatal(diags)
		}
		if doc.Spec["skipTlsVerification"] != true {
			t.Errorf("%s: spec %v", typeName, doc.Spec)
		}

		var skip field
		for _, f := range r.fields {
			if f.attr == "skip_tls_verification" {
				skip = f
			}
		}
		if !skip.absentIsFalse {
			t.Fatalf("%s: skip_tls_verification must read an absent value as false", typeName)
		}
		read := recorder{}
		fromSpec(context.Background(), []field{skip}, map[string]interface{}{"url": "https://registry:8081"}, read)
		if read["skip_tls_verification"] != types.BoolValue(false) {
			t.Errorf("%s: absent read as %v", typeName, read["skip_tls_verification"])
		}
		fromSpec(context.Background(), []field{skip}, map[string]interface{}{"skipTlsVerification": true}, read)
		if read["skip_tls_verification"] != types.BoolValue(true) {
			t.Errorf("%s: true read as %v", typeName, read["skip_tls_verification"])
		}
	}
	// the other booleans keep null for an absent value
	activated := field{attr: "activated", path: []string{"activated"}, kind: boolField}
	read := recorder{}
	fromSpec(context.Background(), []field{activated}, map[string]interface{}{}, read)
	if read["activated"] != types.BoolNull() {
		t.Errorf("absent activated read as %v", read["activated"])
	}
}

func TestMaskedOtherConfigsKeepTheDeclaredValue(t *testing.T) {
	r := kindByType(t, "kafka_cluster")
	declared := map[string]tftypes.Value{
		"sasl.oauthbearer.token.endpoint.url": tftypes.NewValue(tftypes.String, "https://kcm:s3cret@idp.example.com/token"),
		"sasl.jaas.url":                       tftypes.NewValue(tftypes.String, "jdbc:db://host/db?user=kcm&password=s3cret&ssl=true"),
		"client.rack":                         tftypes.NewValue(tftypes.String, "rack-1"),
		"changed":                             tftypes.NewValue(tftypes.String, "https://kcm:s3cret@idp.example.com/other"),
	}
	state := planOf(t, r, map[string]tftypes.Value{
		"name":          tftypes.NewValue(tftypes.String, "payments"),
		"other_configs": tftypes.NewValue(tftypes.Map{ElementType: tftypes.String}, declared),
	})
	spec := map[string]interface{}{"otherConfigs": map[string]interface{}{
		"sasl.oauthbearer.token.endpoint.url": "https://kcm:****@idp.example.com/token",
		"sasl.jaas.url":                       "jdbc:db://host/db?user=kcm&password=****&ssl=true",
		"client.rack":                         "rack-1",
		// changed in KCM: not the masked form of the declared value
		"changed": "https://kcm:****@idp.example.com/different",
	}}
	keepMaskedValues(context.Background(), r.fields, state, spec)
	got := spec["otherConfigs"].(map[string]interface{})
	for _, key := range []string{"sasl.oauthbearer.token.endpoint.url", "sasl.jaas.url", "client.rack"} {
		var want string
		declared[key].As(&want)
		if got[key] != want {
			t.Errorf("%s: %v, want the declared value", key, got[key])
		}
	}
	if got["changed"] != "https://kcm:****@idp.example.com/different" {
		t.Errorf("a value changed in KCM must stay as read: %v", got["changed"])
	}
	if maskCredentials("jdbc:db://h/db;user=a;password=pw;x=1") != "jdbc:db://h/db;user=a;password=****;x=1" {
		t.Errorf("semicolon form: %s", maskCredentials("jdbc:db://h/db;user=a;password=pw;x=1"))
	}
}
