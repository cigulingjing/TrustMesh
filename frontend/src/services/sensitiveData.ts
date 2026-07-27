type JsonValue = string | number | boolean | null | JsonValue[] | { [key: string]: JsonValue };

const sensitiveExactKeys = new Set([
  'credential',
  'authorization_credential',
  'private_key',
  'private_key_pem',
  'agent_private_key',
  'certificate_pem',
  'key_pem',
  'password',
  'secret',
  'token',
]);

const sensitiveFragments = ['api_key', 'apikey', 'privatekey', 'secret_key'];

/**
 * 判断字段名是否代表不能进入前端展示层的敏感材料。
 */
export function isSensitiveKey(key: string): boolean {
  const normalized = key.toLowerCase().replaceAll('-', '_');
  return sensitiveExactKeys.has(normalized) || sensitiveFragments.some((fragment) => normalized.includes(fragment));
}

/**
 * 判断字符串值是否包含 PEM 私钥、完整证书或授权凭证原文。
 */
export function isSensitiveString(value: string): boolean {
  return (
    value.includes('BEGIN PRIVATE KEY') ||
    value.includes('BEGIN EC PRIVATE KEY') ||
    value.includes('BEGIN CERTIFICATE') ||
    value.startsWith('tm-authz-v1.')
  );
}

/**
 * 递归清理 API 响应中的敏感字段，保留可展示的摘要字段。
 */
export function redactSensitiveFields(value: unknown): JsonValue {
  if (Array.isArray(value)) {
    return value.map((item) => redactSensitiveFields(item));
  }
  if (value && typeof value === 'object') {
    const output: Record<string, JsonValue> = {};
    for (const [key, item] of Object.entries(value as Record<string, unknown>)) {
      if (isSensitiveKey(key)) {
        output[key] = '<redacted>';
        continue;
      }
      output[key] = redactSensitiveFields(item);
    }
    return output;
  }
  if (typeof value === 'string' && isSensitiveString(value)) {
    return '<redacted>';
  }
  if (typeof value === 'string' || typeof value === 'number' || typeof value === 'boolean' || value === null) {
    return value;
  }
  return String(value);
}
