import { useState } from 'react';
import { useAudioRecorder } from '../hooks/useAudioRecorder';
import { uploadAudio, generateFormats } from '../services/api';
import type { UploadResponse, Format } from '../types';

export const AudioRecorder = () => {
  const { isRecording, audioBlob, startRecording, stopRecording, error } = useAudioRecorder();
  const [isProcessing, setIsProcessing] = useState(false);
  const [uploadResult, setUploadResult] = useState<UploadResponse | null>(null);
  const [formats, setFormats] = useState<Format[]>([]);

  const handleStartRecording = async () => {
    setUploadResult(null);
    setFormats([]);
    await startRecording();
  };

  const handleUpload = async () => {
    if (!audioBlob) return;

    try {
      setIsProcessing(true);

      // Upload and transcribe
      const result = await uploadAudio(audioBlob);
      setUploadResult(result);

      // Generate all formats
      const generatedFormats = await generateFormats(result.transcription.id);
      setFormats(generatedFormats);
    } catch (err) {
      console.error('Upload failed:', err);
      alert('Failed to process recording. Please try again.');
    } finally {
      setIsProcessing(false);
    }
  };

  const formatTypeLabels: Record<string, string> = {
    bullet_points: 'Bullet Points Summary',
    tweet: 'Tweet',
    haiku: 'Haiku',
    limerick: 'Limerick',
    onion_headline: 'Onion Headline',
    essay: 'Five Paragraph Essay',
  };

  return (
    <div style={{ maxWidth: '800px', margin: '0 auto', padding: '20px' }}>
      <h1>Thought Transcriber</h1>
      <p>Record your thoughts and transform them into various formats</p>

      {error && (
        <div style={{ color: 'red', marginBottom: '20px' }}>
          Error: {error}
        </div>
      )}

      <div style={{ marginBottom: '20px' }}>
        {!isRecording ? (
          <button
            onClick={handleStartRecording}
            style={{
              padding: '15px 30px',
              fontSize: '18px',
              backgroundColor: '#007bff',
              color: 'white',
              border: 'none',
              borderRadius: '8px',
              cursor: 'pointer',
            }}
          >
            Start Recording
          </button>
        ) : (
          <button
            onClick={stopRecording}
            style={{
              padding: '15px 30px',
              fontSize: '18px',
              backgroundColor: '#dc3545',
              color: 'white',
              border: 'none',
              borderRadius: '8px',
              cursor: 'pointer',
              animation: 'pulse 1.5s infinite',
            }}
          >
            Stop Recording
          </button>
        )}
      </div>

      {audioBlob && !uploadResult && (
        <div style={{ marginBottom: '20px' }}>
          <h3>Recording Ready</h3>
          <audio controls src={URL.createObjectURL(audioBlob)} />
          <br />
          <button
            onClick={handleUpload}
            disabled={isProcessing}
            style={{
              marginTop: '10px',
              padding: '10px 20px',
              fontSize: '16px',
              backgroundColor: '#28a745',
              color: 'white',
              border: 'none',
              borderRadius: '8px',
              cursor: isProcessing ? 'not-allowed' : 'pointer',
            }}
          >
            {isProcessing ? 'Processing...' : 'Transcribe & Generate Formats'}
          </button>
        </div>
      )}

      {uploadResult && (
        <div style={{ marginTop: '30px' }}>
          <h2>Transcription</h2>
          <div
            style={{
              padding: '15px',
              backgroundColor: '#f8f9fa',
              borderRadius: '8px',
              marginBottom: '20px',
            }}
          >
            <p style={{ whiteSpace: 'pre-wrap' }}>{uploadResult.transcription.transcript_text}</p>
          </div>

          {formats.length > 0 && (
            <>
              <h2>Generated Formats</h2>
              {formats.map((format) => (
                <div
                  key={format.id}
                  style={{
                    marginBottom: '20px',
                    padding: '15px',
                    border: '1px solid #dee2e6',
                    borderRadius: '8px',
                  }}
                >
                  <h3>{formatTypeLabels[format.format_type]}</h3>
                  <div style={{ whiteSpace: 'pre-wrap' }}>{format.content}</div>
                </div>
              ))}
            </>
          )}
        </div>
      )}

      <style>{`
        @keyframes pulse {
          0%, 100% { opacity: 1; }
          50% { opacity: 0.7; }
        }
      `}</style>
    </div>
  );
};
