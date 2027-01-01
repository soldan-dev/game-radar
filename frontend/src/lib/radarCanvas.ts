/**
 * Radar canvas rendering module
 * @module lib/radarCanvas
 */

import { colorToRgba, colorToRgbaWithOpacity } from "../utils/color";
import type { models } from "../../wailsjs/go/models";

/** Blips that reach the UI later than this are outdated and are not shown. */
export const MAX_BLIP_AGE_MS = 200;

/** A sound not drawn within this time (the window was stalled) is skipped: it would show the past. */
const MAX_UNSEEN_MS = 500;

/** A sound: where it is and how it fades. Times are Date.now() values. */
interface Flash {
    level: number;
    startedAt: number;
    /** false until the flash has been drawn once, so a slow frame cannot swallow a short sound */
    shown: boolean;
}

/**
 * Radar state for canvas rendering
 */
export interface RadarState {
    theme: models.Theme | null;
    sections: (Flash | null)[];
    blips: RadarBlip[];
    stats: RadarStats;
}

/**
 * Blip for radar display
 */
export interface RadarBlip extends Flash {
    angle: number;
    distance: number;
}

/** Counters for one reporting interval */
export interface RadarStats {
    blips: number;
    dropped: number;
    latencySum: number;
    latencyCount: number;
    latencyMax: number;
}

export function createRadarStats(): RadarStats {
    return { blips: 0, dropped: 0, latencySum: 0, latencyCount: 0, latencyMax: 0 };
}

/**
 * Creates initial radar state
 */
export function createRadarState(): RadarState {
    return {
        theme: null,
        sections: [],
        blips: [],
        stats: createRadarStats(),
    };
}

/**
 * Resets radar state for a new theme
 */
export function resetRadarState(state: RadarState, theme: models.Theme): void {
    state.theme = theme;
    state.sections = Array(theme.section_count || 25).fill(null);
    state.blips = [];
}

/** Fade multiplier 1..0: smooth, based on time and not on the number of frames. */
function fade(flash: Flash, duration: number, now: number): number {
    const age = Math.max(0, now - flash.startedAt);
    if (!flash.shown) return age <= MAX_UNSEEN_MS ? 1 : 0;
    const progress = age / duration;
    return progress >= 1 ? 0 : 1 - progress * progress;
}

/** True while something on the radar is still fading and needs new frames. */
export function isRadarActive(state: RadarState): boolean {
    return state.blips.length > 0 || state.sections.some((section) => section !== null);
}

/**
 * Gets section index from angle in degrees
 */
export function getSectionIndex(angleDegrees: number, sectionSizeDegrees: number, sectionCount: number): number {
    const normalizedDegrees = ((angleDegrees % 360) + 360) % 360;
    const offsetDegrees = (normalizedDegrees + sectionSizeDegrees / 2) % 360;
    return Math.floor(offsetDegrees / sectionSizeDegrees) % sectionCount;
}


export interface DrawRadarOptions {
    /** В overlay-режиме подгоняет canvas под фактический размер окна */
    fitToContainer?: boolean;
}

function resolveLogicalSize(
    canvas: HTMLCanvasElement,
    themeSize: number,
    fitToContainer: boolean,
): number {
    if (!fitToContainer) {
        return themeSize;
    }

    const container = canvas.closest(".overlay-root");
    if (!container) {
        return themeSize;
    }

    const fit = Math.min(
        container.clientWidth,
        container.clientHeight,
        themeSize,
    );
    return Math.max(1, fit);
}

/**
 * Main draw function for radar canvas
 */
export function drawRadar(
    ctx: CanvasRenderingContext2D,
    canvas: HTMLCanvasElement,
    state: RadarState,
    options: DrawRadarOptions = {},
    now: number = Date.now(),
): void {
    const theme = state.theme;
    if (!ctx || !theme) return;

    const dpr = window.devicePixelRatio || 1;
    const logicalSize = resolveLogicalSize(
        canvas,
        theme.size,
        options.fitToContainer ?? false,
    );
    const w = Math.max(1, Math.floor(logicalSize * dpr));
    const h = Math.max(1, Math.floor(logicalSize * dpr));

    if (canvas.width !== w || canvas.height !== h) {
        canvas.width = w;
        canvas.height = h;
        canvas.style.width = logicalSize + "px";
        canvas.style.height = logicalSize + "px";
    }

    const c = ctx;
    c.setTransform(1, 0, 0, 1, 0, 0);
    c.clearRect(0, 0, w, h);

    const cx = w / 2;
    const cy = h / 2;
    const lineWidth = theme.border_width * dpr;
    const strokeInset = lineWidth / 2;
    const outerR = Math.min(cx, cy);
    const r = outerR - strokeInset;

    // Background — круг совпадает с внешним краем обводки
    c.fillStyle = colorToRgba(theme.background_color);
    c.beginPath();
    c.arc(cx, cy, outerR, 0, Math.PI * 2);
    c.fill();

    // Concentric rings
    const radarColorRgba = colorToRgba(theme.radar_color);
    c.strokeStyle = radarColorRgba.replace("1)", `${theme.border_opacity})`);
    c.lineWidth = lineWidth;

    for (let i = 0; i <= theme.ring_count; i++) {
        c.beginPath();
        c.arc(cx, cy, (r * i) / theme.ring_count, 0, Math.PI * 2);
        c.stroke();
    }

    // Section size
    const sectionSizeDegrees = theme.section_count ? 360 / theme.section_count : 14.4;

    // Draw sectors
    const sectionDuration = theme.section_timeout || 500;
    for (let i = 0; i < theme.section_count; i++) {
        const startAngle = ((i * sectionSizeDegrees - sectionSizeDegrees / 2 - 90) * Math.PI) / 180;
        const endAngle = (((i + 1) * sectionSizeDegrees - sectionSizeDegrees / 2 - 90) * Math.PI) / 180;
        const section = state.sections[i];
        const brightness = section ? section.level * fade(section, sectionDuration, now) : 0;
        if (section) {
            if (brightness > 0) {
                section.shown = true;
            } else {
                state.sections[i] = null;
            }
        }

        const brightOpacity = theme.section_base_opacity + brightness * theme.section_bright_opacity;

        c.fillStyle = radarColorRgba.replace("1)", `${brightOpacity})`);
        c.beginPath();
        c.moveTo(cx, cy);
        c.arc(cx, cy, r, startAngle, endAngle);
        c.closePath();
        c.fill();

        c.strokeStyle = radarColorRgba.replace("1)", `${theme.border_opacity + brightness * 0.5})`);
        c.lineWidth = lineWidth;

        c.beginPath();
        c.moveTo(cx, cy);
        c.lineTo(cx + Math.cos(startAngle) * r, cy + Math.sin(startAngle) * r);
        c.stroke();

        c.beginPath();
        c.moveTo(cx, cy);
        c.lineTo(cx + Math.cos(endAngle) * r, cy + Math.sin(endAngle) * r);
        c.stroke();
    }

    const drawBlips = theme.show_blips && theme.blip_size > 0 && theme.blip_opacity > 0;
    const blipDuration = theme.blip_timeout || 500;
    const visibleBlips: RadarBlip[] = [];

    for (const b of state.blips) {
        const opacity = fade(b, blipDuration, now);
        if (opacity <= 0) {
            if (!b.shown) state.stats.dropped += 1;
            continue;
        }
        if (!b.shown) {
            b.shown = true;
            const latency = Math.max(0, now - b.startedAt);
            state.stats.latencySum += latency;
            state.stats.latencyCount += 1;
            state.stats.latencyMax = Math.max(state.stats.latencyMax, latency);
        }
        visibleBlips.push(b);

        // Only draw blip dots if enabled
        if (drawBlips) {
            const a = ((b.angle - 90) * Math.PI) / 180;
            const dist = Math.min(1, Math.max(0, b.distance));
            const br = theme.blip_size * dpr + b.level * 2 * dpr;
            const maxDist = Math.max(0, (r - br) / r);
            const x = cx + Math.cos(a) * r * Math.min(dist, maxDist);
            const y = cy + Math.sin(a) * r * Math.min(dist, maxDist);

            c.fillStyle = radarColorRgba.replace("1)", `${theme.blip_opacity * opacity})`);
            c.beginPath();
            c.arc(x, y, br, 0, Math.PI * 2);
            c.fill();
        }
    }

    state.blips = visibleBlips;

    // Radar border
    c.strokeStyle = radarColorRgba.replace("1)", `${theme.border_opacity})`);
    c.lineWidth = lineWidth;
    c.beginPath();
    c.arc(cx, cy, r, 0, Math.PI * 2);
    c.stroke();
}

/** Brightness of the quietest sound that is still shown. */
const MIN_VISIBLE_LEVEL = 0.25;

/**
 * Converts sound intensity to brightness (0..1) on a logarithmic scale, the way loudness is heard.
 * Gain lowers the threshold, so quiet sounds appear, while loud ones stay distinguishable.
 */
export function visibleLevel(intensity: number, gain: number, threshold: number): number {
    const amplified = intensity * gain;
    if (amplified < threshold) return 0;
    if (gain <= threshold) return 1;
    const position = Math.log(amplified / threshold) / Math.log(gain / threshold);
    return Math.min(1, MIN_VISIBLE_LEVEL + (1 - MIN_VISIBLE_LEVEL) * position);
}

/**
 * Adds a blip to radar state. Outdated blips are dropped: showing them would point to the past.
 */
export function addBlip(state: RadarState, data: models.Blip, now: number = Date.now()): void {
    const theme = state.theme;
    if (!theme) return;

    state.stats.blips += 1;
    const measuredAt = data.timestamp || now;
    if (now - measuredAt > MAX_BLIP_AGE_MS) {
        state.stats.dropped += 1;
        return;
    }

    const level = visibleLevel(data.intensity, theme.intensity_multiplier || 2, data.threshold || 0.1);
    if (level <= 0) return;
    state.blips.push({
        angle: data.angle,
        distance: data.distance === 0 ? level : data.distance,
        level,
        startedAt: measuredAt,
        shown: false,
    });

    const sectionCount = state.sections.length;
    const index = getSectionIndex(data.angle, 360 / sectionCount, sectionCount);
    const current = state.sections[index];
    // A quieter sound must not cut short a louder one that is still fading in the same sector.
    if (!current || level >= current.level * fade(current, theme.section_timeout || 500, now)) {
        state.sections[index] = { level, startedAt: measuredAt, shown: false };
    }
}
