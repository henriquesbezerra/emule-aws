const BASE_URL = (globalThis as any)?.process?.env?.PUBLIC_AWS_ENDPOINT ?? "http://localhost:4566";

export type SecretSummary = {
  name: string;
  arn?: string;
  description?: string;
  kmsKeyId?: string;
  lastChangedDate?: number;
  deletedDate?: number;
};

type AWSFilter = {
  Key: "name" | "description" | "tag-key" | "tag-value" | "all";
  Values: string[];
};

type ListSecretsOutput = {
  SecretList?: Array<{
    ARN?: string;
    Name?: string;
    Description?: string;
    KmsKeyId?: string;
    LastChangedDate?: number;
    DeletedDate?: number;
  }>;
};

type CreateSecretOutput = {
  ARN?: string;
  Name?: string;
  VersionId?: string;
};

export type SecretTag = {
  Key: string;
  Value: string;
};

export type SecretDetails = {
  arn?: string;
  name?: string;
  description?: string;
  kmsKeyId?: string;
  createdDate?: number;
  lastChangedDate?: number;
  deletedDate?: number;
  versionIdsToStages?: Record<string, string[]>;
  tags: SecretTag[];
};

async function awsCall<T>(target: string, payload: Record<string, unknown>): Promise<T> {
  const res = await fetch(`${BASE_URL}/`, {
    method: "POST",
    headers: {
      "Content-Type": "application/x-amz-json-1.1",
      "X-Amz-Target": target,
    },
    body: JSON.stringify(payload),
  });

  const text = await res.text();
  let data: any = {};
  if (text) {
    try {
      data = JSON.parse(text);
    } catch {
      data = {};
    }
  }

  if (!res.ok) {
    const errType = data?.__type ? String(data.__type) : "UnknownError";
    const message = data?.message ? String(data.message) : "Falha na chamada AWS compat";
    throw new Error(`${errType}: ${message}`);
  }

  return data as T;
}

export async function listSecrets(filters: AWSFilter[] = []): Promise<SecretSummary[]> {
  const out = await awsCall<ListSecretsOutput>("secretsmanager.ListSecrets", {
    IncludePlannedDeletion: true,
    MaxResults: 100,
    Filters: filters,
  });
  return (out.SecretList ?? []).map((item) => ({
    name: item.Name ?? "",
    arn: item.ARN ?? "",
    description: item.Description ?? "",
    kmsKeyId: item.KmsKeyId ?? "",
    lastChangedDate: item.LastChangedDate,
    deletedDate: item.DeletedDate,
  }));
}

export async function createSecret(name: string, value: string, description = ""): Promise<CreateSecretOutput> {
  return awsCall<CreateSecretOutput>("secretsmanager.CreateSecret", {
    Name: name,
    Description: description,
    SecretString: value,
  });
}

export async function describeSecret(secretId: string): Promise<SecretDetails> {
  const out = await awsCall<any>("secretsmanager.DescribeSecret", { SecretId: secretId });
  return {
    arn: out.ARN,
    name: out.Name,
    description: out.Description,
    kmsKeyId: out.KmsKeyId,
    createdDate: out.CreatedDate,
    lastChangedDate: out.LastChangedDate,
    deletedDate: out.DeletedDate,
    versionIdsToStages: out.VersionIdsToStages ?? {},
    tags: Array.isArray(out.Tags) ? out.Tags : [],
  };
}

export async function deleteSecret(secretId: string, forceDeleteWithoutRecovery = false): Promise<void> {
  await awsCall("secretsmanager.DeleteSecret", {
    SecretId: secretId,
    ...(forceDeleteWithoutRecovery ? { ForceDeleteWithoutRecovery: true } : {}),
  });
}

export async function restoreSecret(secretId: string): Promise<void> {
  await awsCall("secretsmanager.RestoreSecret", {
    SecretId: secretId,
  });
}

export async function tagResource(secretId: string, key: string, value: string): Promise<void> {
  await awsCall("secretsmanager.TagResource", {
    SecretId: secretId,
    Tags: [{ Key: key, Value: value }],
  });
}

export async function untagResource(secretId: string, key: string): Promise<void> {
  await awsCall("secretsmanager.UntagResource", {
    SecretId: secretId,
    TagKeys: [key],
  });
}

export async function putSecretValue(secretId: string, secretString: string, clientRequestToken = ""): Promise<void> {
  await awsCall("secretsmanager.PutSecretValue", {
    SecretId: secretId,
    SecretString: secretString,
    ...(clientRequestToken ? { ClientRequestToken: clientRequestToken } : {}),
  });
}
