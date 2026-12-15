import { PauseIcon, PlayIcon, Repeat1Icon, RotateCcwIcon, SkipBackIcon, SkipForwardIcon } from '@/components/icons';
import { useCallback, useEffect, useRef, useState, type RefObject } from 'react';

import { Button } from '@/components/ui/button';
import { Toggle } from '@/components/ui/toggle';
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip';
import { useI18n } from '@/lib/i18n';
import { cn } from '@/lib/utils';

import type { Sentence } from './types';

/** What the reader needs from a player, whether it's an <audio> or YouTube. */
export interface Player {
    play(): void;
    pause(): void;
    seek(ms: number): void;
    currentMs(): number;
    isPlaying(): boolean;
    setRate(rate: number): void;
}

interface YTPlayer {
    playVideo(): void;
    pauseVideo(): void;
    seekTo(seconds: number, allowSeekAhead: boolean): void;
    getCurrentTime(): number;
    getPlayerState(): number;
    setPlaybackRate(rate: number): void;
    destroy(): void;
}

declare global {
    interface Window {
        YT?: { Player: new (el: HTMLElement, options: object) => YTPlayer };
        onYouTubeIframeAPIReady?: () => void;
    }
}

let youtubeAPI: Promise<void> | null = null;

function loadYouTubeAPI(): Promise<void> {
    youtubeAPI ??= new Promise((resolve) => {
        if (window.YT?.Player) {
            resolve();
            return;
        }
        window.onYouTubeIframeAPIReady = () => resolve();
        const script = document.createElement('script');
        script.src = 'https://www.youtube.com/iframe_api';
        document.head.appendChild(script);
    });

    return youtubeAPI;
}

export function audioPlayer(audio: HTMLAudioElement): Player {
    return {
        play: () => void audio.play(),
        pause: () => audio.pause(),
        seek: (ms) => {
            audio.currentTime = ms / 1000;
        },
        currentMs: () => audio.currentTime * 1000,
        isPlaying: () => !audio.paused,
        setRate: (rate) => {
            audio.playbackRate = rate;
        },
    };
}

/** Embeds a YouTube video and returns a player for it once it's loaded. */
export function useYouTube(videoId: string | null, container: RefObject<HTMLDivElement | null>): Player | null {
    const [player, setPlayer] = useState<Player | null>(null);

    useEffect(() => {
        if (!videoId || !container.current) {
            return;
        }
        let yt: YTPlayer | null = null;
        let cancelled = false;
        const host = document.createElement('div');
        container.current.replaceChildren(host);

        void loadYouTubeAPI().then(() => {
            if (cancelled || !window.YT) {
                return;
            }
            yt = new window.YT.Player(host, {
                videoId,
                width: '100%',
                height: '100%',
                playerVars: { cc_load_policy: 0, modestbranding: 1, rel: 0, playsinline: 1 },
                events: {
                    onReady: () =>
                        setPlayer({
                            play: () => yt?.playVideo(),
                            pause: () => yt?.pauseVideo(),
                            seek: (ms) => yt?.seekTo(ms / 1000, true),
                            currentMs: () => (yt?.getCurrentTime() ?? 0) * 1000,
                            isPlaying: () => yt?.getPlayerState() === 1,
                            setRate: (rate) => yt?.setPlaybackRate(rate),
                        }),
                },
            });
        });

        return () => {
            cancelled = true;
            yt?.destroy();
            setPlayer(null);
        };
    }, [videoId, container]);

    return player;
}

/**
 * Follows the player sentence by sentence: which sentence is playing, and
 * looping it when asked.
 */
export function useSentenceSync(player: Player | null, sentences: Sentence[]) {
    const [active, setActive] = useState<number | null>(null);
    const [playing, setPlaying] = useState(false);
    const [loop, setLoop] = useState(false);
    const loopRef = useRef(loop);
    const activeRef = useRef(active);
    loopRef.current = loop;
    activeRef.current = active;

    useEffect(() => {
        if (!player) {
            return;
        }
        const timer = window.setInterval(() => {
            const now = player.currentMs();
            setPlaying(player.isPlaying());

            const current = activeRef.current;
            if (loopRef.current && current !== null && player.isPlaying()) {
                const s = sentences[current];
                if (s?.end_ms != null && now >= s.end_ms) {
                    player.seek(s.start_ms ?? 0);
                    return;
                }
            }

            const index = sentences.findIndex(
                (s) => s.start_ms != null && s.end_ms != null && now >= s.start_ms && now < s.end_ms,
            );
            if (index >= 0 && index !== current) {
                setActive(index);
            }
        }, 100);

        return () => window.clearInterval(timer);
    }, [player, sentences]);

    const playSentence = useCallback(
        (index: number) => {
            const s = sentences[index];
            if (!player || !s || s.start_ms == null) {
                return;
            }
            setActive(index);
            player.seek(s.start_ms);
            player.play();
        },
        [player, sentences],
    );

    return { active, playing, loop, setLoop, playSentence };
}

interface MediaControlsProps {
    player: Player | null;
    sync: ReturnType<typeof useSentenceSync>;
    count: number;
}

const rates = [0.75, 1, 1.25];

/** Play, replay, previous and next sentence, loop and speed. */
export function MediaControls({ player, sync, count }: MediaControlsProps) {
    const { t } = useI18n();
    const [rate, setRate] = useState(1);
    const current = sync.active ?? 0;

    return (
        <div className="sticky bottom-[max(0.75rem,env(safe-area-inset-bottom))] z-10 mx-auto flex w-fit items-center gap-1 rounded-full border bg-background/95 p-1 shadow-lg backdrop-blur">
            <Control
                label={t.app.reader.previous}
                onClick={() => sync.playSentence(Math.max(0, current - 1))}
                disabled={!player}
            >
                <SkipBackIcon />
            </Control>
            <Control label={t.app.reader.replay} onClick={() => sync.playSentence(current)} disabled={!player}>
                <RotateCcwIcon />
            </Control>
            <Button
                size="icon-lg"
                className="rounded-full"
                disabled={!player}
                aria-label={sync.playing ? t.app.reader.pause : t.app.reader.play}
                onClick={() =>
                    sync.playing ? player?.pause() : sync.active === null ? sync.playSentence(0) : player?.play()
                }
            >
                {sync.playing ? <PauseIcon /> : <PlayIcon />}
            </Button>
            <Control
                label={t.app.reader.next}
                onClick={() => sync.playSentence(Math.min(count - 1, current + 1))}
                disabled={!player}
            >
                <SkipForwardIcon />
            </Control>
            <Tooltip>
                <TooltipTrigger
                    render={
                        <Toggle
                            size="sm"
                            className="rounded-full"
                            pressed={sync.loop}
                            onPressedChange={sync.setLoop}
                            aria-label={t.app.reader.loop}
                        />
                    }
                >
                    <Repeat1Icon />
                </TooltipTrigger>
                <TooltipContent>{t.app.reader.loop}</TooltipContent>
            </Tooltip>
            <Button
                variant="ghost"
                size="sm"
                className={cn('w-12 rounded-full font-mono text-xs tabular-nums')}
                onClick={() => {
                    const next = rates[(rates.indexOf(rate) + 1) % rates.length];
                    setRate(next);
                    player?.setRate(next);
                }}
                aria-label={t.app.reader.speed}
            >
                {rate}×
            </Button>
        </div>
    );
}

function Control({
    label,
    onClick,
    disabled,
    children,
}: {
    label: string;
    onClick: () => void;
    disabled: boolean;
    children: React.ReactNode;
}) {
    return (
        <Tooltip>
            <TooltipTrigger
                render={
                    <Button
                        variant="ghost"
                        size="icon"
                        className="rounded-full"
                        onClick={onClick}
                        disabled={disabled}
                        aria-label={label}
                    />
                }
            >
                {children}
            </TooltipTrigger>
            <TooltipContent>{label}</TooltipContent>
        </Tooltip>
    );
}
