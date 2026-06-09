import { useEffect, useRef } from 'react';
import Hls from 'hls.js';

interface Props {
  src: string;
}

export default function HLSPlayer({ src }: Props) {
  const audioRef = useRef<HTMLAudioElement>(null);

  useEffect(() => {
    const audio = audioRef.current;
    if (!audio) return;

    if (Hls.isSupported()) {
      const hls = new Hls({
        // Start playback close to the live edge, not the oldest buffered segment.
        liveSyncDurationCount: 1,
        // Resync if playback falls more than 3 segments behind the live edge.
        liveMaxLatencyDurationCount: 3,
        // Discard played segments immediately so the user cannot rewind.
        liveBackBufferLength: 0,
      });
      hls.loadSource(src);
      hls.attachMedia(audio as unknown as HTMLMediaElement);

      // Kick off playback once the manifest is ready. autoPlay alone is not
      // reliable after async library setup — explicit play() is required.
      hls.on(Hls.Events.MANIFEST_PARSED, () => {
        audio.play().catch(() => {});
      });

      // Recover from fatal errors. Network errors (including 503 "stream not yet
      // available") reload the source from scratch after a short delay so the
      // player self-heals when a stream starts after the monitor is opened.
      hls.on(Hls.Events.ERROR, (_event, data) => {
        if (!data.fatal) return;
        if (data.type === Hls.ErrorTypes.NETWORK_ERROR) {
          setTimeout(() => {
            if (!hls) return;
            hls.loadSource(src);
            hls.startLoad();
          }, 3000);
        } else if (data.type === Hls.ErrorTypes.MEDIA_ERROR) {
          hls.recoverMediaError();
        } else {
          hls.destroy();
        }
      });

      return () => hls.destroy();
    } else if (audio.canPlayType('application/vnd.apple.mpegurl')) {
      // Native HLS (Safari): set src and kick off playback explicitly.
      audio.src = src;
      audio.play().catch(() => {});
    }
  }, [src]);

  return <audio ref={audioRef} controls autoPlay style={{ width: '100%', marginTop: '0.5rem' }} />;
}
