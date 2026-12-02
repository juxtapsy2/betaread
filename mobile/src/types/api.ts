export interface HealthResponse {
  status: string;
  version?: string;
}

export type AnalysisStatus = 'pending' | 'processing' | 'completed' | 'failed';

export interface Upload {
  id: string;
  content_type: string;
  byte_size: number;
}

export interface AnalysisSummary {
  id: string;
  upload_id: string;
  status: AnalysisStatus;
  error?: string | null;
  created_at: string;
  completed_at?: string | null;
}

export interface BBox {
  x: number;
  y: number;
  w: number;
  h: number;
}

export interface ColorGroup {
  id: string;
  position: number;
  rgb: [number, number, number];
  label: string;
  hold_count: number;
}

export interface Hold {
  id: string;
  color_group_id: string | null;
  bbox: BBox;
  rgb: [number, number, number];
  confidence?: number | null;
  source: 'ai' | 'user';
  created_at: string;
}

export interface BetaStep {
  position: number;
  hold_id: string;
  confidence: number;
}

export interface Beta {
  steps: BetaStep[];
  overall_confidence: number;
  notes: string[];
  confirmed: boolean;
}

export interface AnalysisDetail {
  id: string;
  upload_id: string;
  status: AnalysisStatus;
  error?: string | null;
  image_url: string;
  width?: number | null;
  height?: number | null;
  created_at: string;
  completed_at?: string | null;
  color_groups: ColorGroup[];
  holds: Hold[];
  beta?: Beta | null;
}

export interface ApiErrorBody {
  error: {
    code: string;
    message: string;
  };
}
