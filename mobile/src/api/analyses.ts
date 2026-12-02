import { apiDelete, apiGet, apiPatch, apiPost, apiPostFormData } from './client';
import type {
  AnalysisDetail,
  AnalysisSummary,
  Beta,
  Hold,
  Upload,
} from '@/types/api';

export interface NewHoldInput {
  x: number;
  y: number;
  w: number;
  h: number;
  color_group_id: string;
}

export function uploadWallImage(asset: {
  uri: string;
  fileName?: string | null;
  mimeType?: string | null;
  file?: File | null;
}): Promise<Upload> {
  const formData = new FormData();
  if (asset.file) {
    formData.append('image', asset.file);
  } else {
    formData.append('image', {
      uri: asset.uri,
      name: asset.fileName ?? 'wall.jpg',
      type: asset.mimeType ?? 'image/jpeg',
    } as unknown as Blob);
  }
  return apiPostFormData<Upload>('/api/v1/uploads', formData, { timeoutMs: 60_000 });
}

export function createAnalysis(uploadId: string): Promise<AnalysisSummary> {
  return apiPost<AnalysisSummary>('/api/v1/analyses', { upload_id: uploadId });
}

export function listAnalyses(limit = 20): Promise<{ items: AnalysisSummary[] }> {
  return apiGet<{ items: AnalysisSummary[] }>(`/api/v1/analyses?limit=${limit}`);
}

export function getAnalysis(analysisId: string): Promise<AnalysisDetail> {
  return apiGet<AnalysisDetail>(`/api/v1/analyses/${analysisId}`, { timeoutMs: 15_000 });
}

export function generateBeta(analysisId: string, colorGroupId: string): Promise<Beta> {
  return apiPost<Beta>(`/api/v1/analyses/${analysisId}/beta`, {
    color_group_id: colorGroupId,
  });
}

export function confirmBeta(analysisId: string, confirmed: boolean): Promise<Beta> {
  return apiPatch<Beta>(`/api/v1/analyses/${analysisId}/beta`, { confirmed });
}

export function addHold(analysisId: string, input: NewHoldInput): Promise<Hold> {
  return apiPost<Hold>(`/api/v1/analyses/${analysisId}/holds`, input);
}

export function updateHoldGroup(
  analysisId: string,
  holdId: string,
  colorGroupId: string,
): Promise<Hold> {
  return apiPatch<Hold>(`/api/v1/analyses/${analysisId}/holds/${holdId}`, {
    color_group_id: colorGroupId,
  });
}

export function deleteHold(analysisId: string, holdId: string): Promise<void> {
  return apiDelete(`/api/v1/analyses/${analysisId}/holds/${holdId}`);
}
