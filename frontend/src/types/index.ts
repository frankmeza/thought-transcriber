export interface Recording {
  id: string;
  user_id?: string;
  audio_url: string;
  file_size_bytes?: number;
  duration_seconds?: number;
  created_at: string;
  updated_at: string;
}

export interface Transcription {
  id: string;
  recording_id: string;
  transcript_text: string;
  language?: string;
  confidence?: number;
  transcription_service: string;
  created_at: string;
}

export interface Format {
  id: string;
  transcription_id: string;
  format_type: FormatType;
  content: string;
  llm_service: string;
  created_at: string;
}

export type FormatType =
  | 'bullet_points'
  | 'tweet'
  | 'haiku'
  | 'limerick'
  | 'onion_headline'
  | 'essay';

export interface RecordingWithDetails extends Recording {
  transcription?: Transcription;
  formats?: Format[];
}

export interface UploadResponse {
  recording: Recording;
  transcription: Transcription;
}
