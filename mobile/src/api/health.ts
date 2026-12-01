import { apiGet } from './client';
import type { HealthResponse } from '@/types/api';

export function getBackendHealth(): Promise<HealthResponse> {
  return apiGet<HealthResponse>('/api/v1/health/live');
}
