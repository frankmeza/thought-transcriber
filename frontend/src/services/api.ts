import axios from 'axios';
import type { RecordingWithDetails, UploadResponse, Format } from '../types';

const API_BASE_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080/api/v1';

const api = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

export const uploadAudio = async (audioBlob: Blob): Promise<UploadResponse> => {
  const formData = new FormData();
  formData.append('audio', audioBlob, 'recording.webm');

  const response = await api.post<UploadResponse>('/recordings', formData, {
    headers: {
      'Content-Type': 'multipart/form-data',
    },
  });

  return response.data;
};

export const generateFormats = async (transcriptionId: string): Promise<Format[]> => {
  const response = await api.post<Format[]>(`/transcriptions/${transcriptionId}/formats`);
  return response.data;
};

export const getRecording = async (recordingId: string): Promise<RecordingWithDetails> => {
  const response = await api.get<RecordingWithDetails>(`/recordings/${recordingId}`);
  return response.data;
};

export const listRecordings = async (): Promise<RecordingWithDetails[]> => {
  const response = await api.get<RecordingWithDetails[]>('/recordings');
  return response.data;
};
