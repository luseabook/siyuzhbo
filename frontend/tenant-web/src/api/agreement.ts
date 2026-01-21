import request from './request'

// Agreement Configuration Types
export interface AgreementConfig {
  id: string
  tenant_id: string
  user_agreement: string
  privacy_policy: string
  created_at: string
  updated_at: string
}

export interface UpdateAgreementConfigRequest {
  user_agreement?: string
  privacy_policy?: string
}

export interface AgreementConfigResponse {
  config: AgreementConfig
}

// API Functions

/**
 * Get agreement configuration
 * GET /api/v1/operator/agreement/config
 */
export function getAgreementConfig(): Promise<AgreementConfigResponse> {
  return request.get('/operator/agreement/config')
}

/**
 * Update agreement configuration
 * PUT /api/v1/operator/agreement/config
 */
export function updateAgreementConfig(data: UpdateAgreementConfigRequest): Promise<AgreementConfigResponse> {
  return request.put('/operator/agreement/config', data)
}
