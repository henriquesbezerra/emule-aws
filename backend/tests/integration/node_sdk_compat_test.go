package integration

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	httpx "emule-aws/backend/internal/http"
	"emule-aws/backend/internal/secretsmanager/repository"
	"emule-aws/backend/internal/secretsmanager/service"
	sqlitestore "emule-aws/backend/internal/storage/sqlite"
)

func TestNodeSDKCompatSuite(t *testing.T) {
	if os.Getenv("EMULE_AWS_ENABLE_NODE_SDK_TESTS") != "1" {
		t.Skip("set EMULE_AWS_ENABLE_NODE_SDK_TESTS=1 to run Node SDK compatibility suite")
	}
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node runtime not found")
	}
	if _, err := exec.LookPath("npm"); err != nil {
		t.Skip("npm not found")
	}

	server := newAWSCompatTestServer(t)
	defer server.Close()

	nodeWorkspace := t.TempDir()
	installNodeSDKDeps(t, nodeWorkspace)

	t.Run("aws-sdk-v3-core-flow", func(t *testing.T) {
		runNodeScript(t, nodeWorkspace, v3FlowScript(), server.URL)
	})

	t.Run("aws-sdk-v2-core-flow-and-errors", func(t *testing.T) {
		runNodeScript(t, nodeWorkspace, v2FlowAndErrorScript(), server.URL)
	})
}

func newAWSCompatTestServer(t *testing.T) *httptest.Server {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	dbPath := filepath.Join(t.TempDir(), "compat.sqlite")
	db, err := sqlitestore.Open(ctx, dbPath)
	if err != nil {
		t.Fatalf("failed to open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	repo := repository.NewSQLiteRepository(db)
	svc := service.New(repo, 64)

	mux := http.NewServeMux()
	httpx.NewAWSCompatHandler(svc, "us-east-1", "000000000000").RegisterService(mux)
	return httptest.NewServer(mux)
}

func installNodeSDKDeps(t *testing.T, dir string) {
	t.Helper()

	cmd := exec.Command("npm", "init", "-y")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("npm init failed: %v\n%s", err, string(out))
	}

	cmd = exec.Command("npm", "install", "--silent", "aws-sdk", "@aws-sdk/client-secrets-manager")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("npm install failed: %v\n%s", err, string(out))
	}
}

func runNodeScript(t *testing.T, dir, content, endpoint string) {
	t.Helper()

	scriptPath := filepath.Join(dir, "run.mjs")
	if err := os.WriteFile(scriptPath, []byte(content), 0o600); err != nil {
		t.Fatalf("failed to write node script: %v", err)
	}

	cmd := exec.Command("node", scriptPath)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"AWS_ACCESS_KEY_ID=test",
		"AWS_SECRET_ACCESS_KEY=test",
		"AWS_REGION=us-east-1",
		"EMULE_AWS_ENDPOINT="+endpoint,
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("node script failed: %v\n%s", err, string(out))
	}
}

func v3FlowScript() string {
	return `
import assert from "node:assert/strict";
import {
  SecretsManagerClient,
  CreateSecretCommand,
  GetSecretValueCommand,
  PutSecretValueCommand,
  DescribeSecretCommand,
  ListSecretsCommand,
  DeleteSecretCommand
} from "@aws-sdk/client-secrets-manager";

const client = new SecretsManagerClient({
  region: process.env.AWS_REGION,
  endpoint: process.env.EMULE_AWS_ENDPOINT,
  credentials: {
    accessKeyId: process.env.AWS_ACCESS_KEY_ID,
    secretAccessKey: process.env.AWS_SECRET_ACCESS_KEY
  }
});

const created = await client.send(new CreateSecretCommand({
  Name: "node-v3-secret",
  SecretString: "alpha"
}));
assert.equal(created.Name, "node-v3-secret");
assert.ok(created.ARN);
assert.ok(created.VersionId);

const got = await client.send(new GetSecretValueCommand({ SecretId: "node-v3-secret" }));
assert.equal(got.SecretString, "alpha");
assert.ok(Array.isArray(got.VersionStages));

const put = await client.send(new PutSecretValueCommand({
  SecretId: "node-v3-secret",
  SecretString: "beta",
  VersionStages: ["AWSCURRENT"]
}));
assert.equal(put.Name, "node-v3-secret");
assert.ok(put.VersionId);

const described = await client.send(new DescribeSecretCommand({ SecretId: "node-v3-secret" }));
assert.equal(described.Name, "node-v3-secret");
assert.ok(described.VersionIdsToStages);

const listed = await client.send(new ListSecretsCommand({
  Filters: [{ Key: "name", Values: ["node-v3"] }]
}));
assert.ok(Array.isArray(listed.SecretList));
assert.ok(listed.SecretList.some((s) => s.Name === "node-v3-secret"));

const deleted = await client.send(new DeleteSecretCommand({
  SecretId: "node-v3-secret",
  ForceDeleteWithoutRecovery: true
}));
assert.equal(deleted.Name, "node-v3-secret");
`
}

func v2FlowAndErrorScript() string {
	return `
import assert from "node:assert/strict";
import AWS from "aws-sdk";

const sm = new AWS.SecretsManager({
  region: process.env.AWS_REGION,
  endpoint: process.env.EMULE_AWS_ENDPOINT,
  accessKeyId: process.env.AWS_ACCESS_KEY_ID,
  secretAccessKey: process.env.AWS_SECRET_ACCESS_KEY,
  sslEnabled: false,
  s3ForcePathStyle: true
});

const createOut = await sm.createSecret({
  Name: "node-v2-secret",
  SecretString: "one"
}).promise();
assert.equal(createOut.Name, "node-v2-secret");
assert.ok(createOut.ARN);

let duplicatedError = null;
try {
  await sm.createSecret({ Name: "node-v2-secret", SecretString: "dup" }).promise();
} catch (err) {
  duplicatedError = err;
}
assert.ok(duplicatedError, "expected duplicate create to fail");
assert.equal(duplicatedError.code, "ResourceExistsException");

const nextTokenErrorPromise = sm.listSecrets({
  NextToken: "not-a-number",
  MaxResults: 5
}).promise();

let invalidNextTokenError = null;
try {
  await nextTokenErrorPromise;
} catch (err) {
  invalidNextTokenError = err;
}
assert.ok(invalidNextTokenError, "expected invalid next token to fail");
assert.equal(invalidNextTokenError.code, "InvalidNextTokenException");
`
}
