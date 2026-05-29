import React, { ChangeEvent, FormEvent } from 'react';
import {
  FieldSet,
  InlineField,
  InlineSwitch,
  Input,
  Select,
  SecretInput,
  SecretTextArea,
} from '@grafana/ui';
import { DataSourcePluginOptionsEditorProps } from '@grafana/data';

import { E6DataSourceOptions, E6QueryFormat, E6SecureJsonData } from '../types';

type Props = DataSourcePluginOptionsEditorProps<E6DataSourceOptions, E6SecureJsonData>;

const LABEL_WIDTH = 22;
const INPUT_WIDTH = 40;

export function ConfigEditor(props: Props) {
  const { options, onOptionsChange } = props;
  const { jsonData, secureJsonFields, secureJsonData } = options;

  const onJsonChange = <K extends keyof E6DataSourceOptions>(key: K) => (
    event: ChangeEvent<HTMLInputElement>
  ) => {
    const raw = event.target.value;
    const numericKeys: Array<keyof E6DataSourceOptions> = [
      'port', 'queryTimeoutSeconds', 'maxRows', 'maxConcurrentQueries',
      'retries', 'retryPauseSeconds', 'metadataCacheTtlSeconds',
    ];
    const value = numericKeys.includes(key)
      ? (raw === '' ? undefined : Number(raw))
      : raw;
    onOptionsChange({ ...options, jsonData: { ...jsonData, [key]: value } });
  };

  const onToggle = <K extends keyof E6DataSourceOptions>(key: K) => (event: ChangeEvent<HTMLInputElement>) => {
    onOptionsChange({ ...options, jsonData: { ...jsonData, [key]: event.currentTarget.checked } });
  };

  const onSecretChange = (key: keyof E6SecureJsonData) => (
    event: FormEvent<HTMLInputElement | HTMLTextAreaElement>
  ) => {
    onOptionsChange({ ...options, secureJsonData: { ...secureJsonData, [key]: event.currentTarget.value } });
  };

  const onResetSecret = (key: keyof E6SecureJsonData) => () => {
    onOptionsChange({
      ...options,
      secureJsonFields: { ...secureJsonFields, [key]: false },
      secureJsonData: { ...secureJsonData, [key]: '' },
    });
  };

  return (
    <>
      <FieldSet label="Connection">
        <InlineField label="Host" labelWidth={LABEL_WIDTH} required tooltip="e6data engine/planner host (no scheme or port)">
          <Input width={INPUT_WIDTH} value={jsonData.host ?? ''} placeholder="engine.e6data.com" onChange={onJsonChange('host')} />
        </InlineField>
        <InlineField label="Port" labelWidth={LABEL_WIDTH}>
          <Input width={INPUT_WIDTH} type="number" value={jsonData.port ?? 443} onChange={onJsonChange('port')} />
        </InlineField>
        <InlineField label="Cluster name" labelWidth={LABEL_WIDTH} tooltip="e6data cluster name/UUID">
          <Input width={INPUT_WIDTH} value={jsonData.clusterName ?? ''} onChange={onJsonChange('clusterName')} />
        </InlineField>
        <InlineField label="Catalog" labelWidth={LABEL_WIDTH}>
          <Input width={INPUT_WIDTH} value={jsonData.catalog ?? ''} onChange={onJsonChange('catalog')} />
        </InlineField>
        <InlineField label="Database" labelWidth={LABEL_WIDTH}>
          <Input width={INPUT_WIDTH} value={jsonData.database ?? ''} onChange={onJsonChange('database')} />
        </InlineField>
      </FieldSet>

      <FieldSet label="Authentication">
        <InlineField label="Username" labelWidth={LABEL_WIDTH} required>
          <Input width={INPUT_WIDTH} value={jsonData.username ?? ''} placeholder="you@e6data.com" onChange={onJsonChange('username')} />
        </InlineField>
        <InlineField label="Access token" labelWidth={LABEL_WIDTH} required tooltip="Stored encrypted server-side; never sent to the browser">
          <SecretInput
            width={INPUT_WIDTH}
            isConfigured={!!secureJsonFields?.accessToken}
            value={secureJsonData?.accessToken ?? ''}
            placeholder="e6data access token"
            onChange={onSecretChange('accessToken')}
            onReset={onResetSecret('accessToken')}
          />
        </InlineField>
      </FieldSet>

      <FieldSet label="TLS / Security">
        <InlineField label="TLS enabled" labelWidth={LABEL_WIDTH}>
          <InlineSwitch value={jsonData.tlsEnabled ?? true} onChange={onToggle('tlsEnabled')} />
        </InlineField>
        <InlineField label="Skip TLS verify" labelWidth={LABEL_WIDTH} tooltip="Insecure: disables certificate verification. Avoid in production.">
          <InlineSwitch value={jsonData.tlsSkipVerify ?? false} onChange={onToggle('tlsSkipVerify')} />
        </InlineField>
        <InlineField label="CA certificate" labelWidth={LABEL_WIDTH} tooltip="Optional custom CA bundle (PEM)">
          <SecretTextArea
            cols={45}
            rows={6}
            isConfigured={!!secureJsonFields?.caCert}
            value={secureJsonData?.caCert ?? ''}
            placeholder="-----BEGIN CERTIFICATE-----"
            onChange={onSecretChange('caCert')}
            onReset={onResetSecret('caCert')}
          />
        </InlineField>
        <InlineField label="Allow private networks" labelWidth={LABEL_WIDTH} tooltip="Permit private/loopback hosts for self-hosted clusters (SSRF guard relaxed; metadata endpoints stay blocked)">
          <InlineSwitch value={jsonData.allowPrivateNetworks ?? false} onChange={onToggle('allowPrivateNetworks')} />
        </InlineField>
      </FieldSet>

      <FieldSet label="Performance">
        <InlineField label="Query timeout (s)" labelWidth={LABEL_WIDTH}>
          <Input width={INPUT_WIDTH} type="number" value={jsonData.queryTimeoutSeconds ?? 300} onChange={onJsonChange('queryTimeoutSeconds')} />
        </InlineField>
        <InlineField label="Max rows" labelWidth={LABEL_WIDTH}>
          <Input width={INPUT_WIDTH} type="number" value={jsonData.maxRows ?? 1000000} onChange={onJsonChange('maxRows')} />
        </InlineField>
        <InlineField label="Max concurrent queries" labelWidth={LABEL_WIDTH}>
          <Input width={INPUT_WIDTH} type="number" value={jsonData.maxConcurrentQueries ?? 10} onChange={onJsonChange('maxConcurrentQueries')} />
        </InlineField>
        <InlineField label="Retries" labelWidth={LABEL_WIDTH} tooltip="Transient-failure retry attempts (network / rate limit)">
          <Input width={INPUT_WIDTH} type="number" value={jsonData.retries ?? 4} onChange={onJsonChange('retries')} />
        </InlineField>
        <InlineField label="Retry pause (s)" labelWidth={LABEL_WIDTH} tooltip="Fixed delay between retries; 0 uses exponential backoff">
          <Input width={INPUT_WIDTH} type="number" value={jsonData.retryPauseSeconds ?? 0} onChange={onJsonChange('retryPauseSeconds')} />
        </InlineField>
        <InlineField label="Metadata cache TTL (s)" labelWidth={LABEL_WIDTH} tooltip="Cache lifetime for catalogs/schemas/tables/columns; 0 disables">
          <Input width={INPUT_WIDTH} type="number" value={jsonData.metadataCacheTtlSeconds ?? 60} onChange={onJsonChange('metadataCacheTtlSeconds')} />
        </InlineField>
      </FieldSet>

      <FieldSet label="Behavior">
        <InlineField label="Default query format" labelWidth={LABEL_WIDTH}>
          <Select
            width={INPUT_WIDTH}
            options={[
              { label: 'Table', value: 'table' },
              { label: 'Time series', value: 'time_series' },
            ]}
            value={jsonData.defaultQueryFormat ?? 'table'}
            onChange={(v) => onOptionsChange({ ...options, jsonData: { ...jsonData, defaultQueryFormat: v.value as E6QueryFormat } })}
          />
        </InlineField>
        <InlineField label="Debug logging" labelWidth={LABEL_WIDTH} tooltip="Verbose (redacted) backend logging for troubleshooting">
          <InlineSwitch value={jsonData.debug ?? false} onChange={onToggle('debug')} />
        </InlineField>
      </FieldSet>
    </>
  );
}
