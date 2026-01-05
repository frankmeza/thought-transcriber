-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- Create recordings table
CREATE TABLE IF NOT EXISTS recordings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id VARCHAR(255), -- For future auth integration
    audio_url VARCHAR(500) NOT NULL, -- R2 storage URL
    file_size_bytes BIGINT,
    duration_seconds DECIMAL(10, 2),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Create transcriptions table
CREATE TABLE IF NOT EXISTS transcriptions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    recording_id UUID NOT NULL REFERENCES recordings(id) ON DELETE CASCADE,
    transcript_text TEXT NOT NULL,
    language VARCHAR(10),
    confidence DECIMAL(3, 2), -- 0.00 to 1.00
    transcription_service VARCHAR(50) DEFAULT 'whisper',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE(recording_id) -- One transcription per recording
);

-- Create formats table (stores all generated formats)
CREATE TABLE IF NOT EXISTS formats (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    transcription_id UUID NOT NULL REFERENCES transcriptions(id) ON DELETE CASCADE,
    format_type VARCHAR(50) NOT NULL, -- 'bullet_points', 'tweet', 'haiku', 'limerick', 'onion_headline', 'essay'
    content TEXT NOT NULL,
    llm_service VARCHAR(50) DEFAULT 'claude',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Create indexes for better query performance
CREATE INDEX idx_recordings_user_id ON recordings(user_id);
CREATE INDEX idx_recordings_created_at ON recordings(created_at DESC);
CREATE INDEX idx_transcriptions_recording_id ON transcriptions(recording_id);
CREATE INDEX idx_formats_transcription_id ON formats(transcription_id);
CREATE INDEX idx_formats_format_type ON formats(format_type);

-- Add full-text search capability
CREATE INDEX idx_transcriptions_text_search ON transcriptions USING gin(to_tsvector('english', transcript_text));
CREATE INDEX idx_formats_content_search ON formats USING gin(to_tsvector('english', content));
