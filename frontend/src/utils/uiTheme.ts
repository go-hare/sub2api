import { ref } from 'vue'

export type UIThemeBaseStyle = 'default' | 'silk-pastel' | 'silk-pure'
export type UIThemeButtonStyle = 'inverse' | 'accent'
export type UIThemeRadiusScale = 'compact' | 'standard' | 'silk'
export type UIThemeColorMode = 'system' | 'light' | 'dark'
export type UIThemeHomeLayout = 'classic' | 'chatbot-hero' | 'minimal'
export type UIThemeShellLayout = 'sidebar' | 'floating' | 'topnav'
export type UIThemeAuthLayout = 'centered' | 'split'
export type UIThemeContentWidth = 'fluid' | 'contained'

export interface UIThemePreset {
  id: string
  name: string
  base_style: UIThemeBaseStyle
  accent_color: string
  primary_button_style: UIThemeButtonStyle
  radius_scale: UIThemeRadiusScale
  surface_gradient: boolean
  glass_blur: boolean
  default_color_mode: UIThemeColorMode
  home_layout: UIThemeHomeLayout
  shell_layout: UIThemeShellLayout
  auth_layout: UIThemeAuthLayout
  content_width: UIThemeContentWidth
}

export interface UIThemeConfig {
  active_template_id: string
  active_style: UIThemePreset
  custom_templates: UIThemePreset[]
}

const UI_THEME_CACHE_KEY = 'sub2api_ui_theme_cache'

export const BUILTIN_UI_THEME_PRESETS: UIThemePreset[] = [
  {
    id: 'default',
    name: 'Sub2API 默认青翠',
    base_style: 'default',
    accent_color: '#14b8a6',
    primary_button_style: 'accent',
    radius_scale: 'standard',
    surface_gradient: false,
    glass_blur: true,
    default_color_mode: 'system',
    home_layout: 'classic',
    shell_layout: 'sidebar',
    auth_layout: 'centered',
    content_width: 'fluid'
  },
  {
    id: 'silk-pastel',
    name: '柔雾丝绸 (Chatbot)',
    base_style: 'silk-pastel',
    accent_color: '#5b47c9',
    primary_button_style: 'inverse',
    radius_scale: 'silk',
    surface_gradient: true,
    glass_blur: true,
    default_color_mode: 'light',
    home_layout: 'chatbot-hero',
    shell_layout: 'floating',
    auth_layout: 'split',
    content_width: 'contained'
  },
  {
    id: 'silk-pure',
    name: '极简纯白 (Chatbot)',
    base_style: 'silk-pure',
    accent_color: '#5b47c9',
    primary_button_style: 'inverse',
    radius_scale: 'silk',
    surface_gradient: false,
    glass_blur: true,
    default_color_mode: 'light',
    home_layout: 'chatbot-hero',
    shell_layout: 'floating',
    auth_layout: 'centered',
    content_width: 'contained'
  },
  {
    id: 'topbar-clean',
    name: '顶栏宽屏工作台',
    base_style: 'silk-pure',
    accent_color: '#2563eb',
    primary_button_style: 'inverse',
    radius_scale: 'silk',
    surface_gradient: false,
    glass_blur: true,
    default_color_mode: 'light',
    home_layout: 'minimal',
    shell_layout: 'topnav',
    auth_layout: 'centered',
    content_width: 'contained'
  }
]

/** Reactive currently-applied UI preset (updates live during Settings preview and on server config load). */
export const activeUIThemePreset = ref<UIThemePreset>({ ...BUILTIN_UI_THEME_PRESETS[0] })

export const QUICK_ACCENT_COLORS = [
  { hex: '#5b47c9', label: 'Violet' },
  { hex: '#14b8a6', label: 'Teal' },
  { hex: '#2563eb', label: 'Blue' },
  { hex: '#17614a', label: 'Forest' },
  { hex: '#c25732', label: 'Terracotta' },
  { hex: '#e11d48', label: 'Rose' },
  { hex: '#18181b', label: 'Ink' }
] as const

export function getDefaultUIThemeConfig(): UIThemeConfig {
  return {
    active_template_id: 'default',
    active_style: { ...BUILTIN_UI_THEME_PRESETS[0] },
    custom_templates: []
  }
}

export function isValidHexColor(raw: string): boolean {
  return /^#[0-9a-fA-F]{6}$/.test(raw.trim())
}

export function normalizeUIThemePreset(
  input: Partial<UIThemePreset> | null | undefined,
  fallback: UIThemePreset = BUILTIN_UI_THEME_PRESETS[0]
): UIThemePreset {
  const baseStyle: UIThemeBaseStyle =
    input?.base_style === 'silk-pastel' || input?.base_style === 'silk-pure' || input?.base_style === 'default'
      ? input.base_style
      : fallback.base_style

  const rawAccent = (input?.accent_color || '').trim().toLowerCase()
  const accentColor = isValidHexColor(rawAccent) ? rawAccent : fallback.accent_color

  const btnStyle: UIThemeButtonStyle =
    input?.primary_button_style === 'inverse' || input?.primary_button_style === 'accent'
      ? input.primary_button_style
      : fallback.primary_button_style

  const radiusScale: UIThemeRadiusScale =
    input?.radius_scale === 'compact' || input?.radius_scale === 'standard' || input?.radius_scale === 'silk'
      ? input.radius_scale
      : fallback.radius_scale

  const colorMode: UIThemeColorMode =
    input?.default_color_mode === 'system' || input?.default_color_mode === 'light' || input?.default_color_mode === 'dark'
      ? input.default_color_mode
      : fallback.default_color_mode

  const defaultHomeLayout: UIThemeHomeLayout = baseStyle === 'default' ? 'classic' : 'chatbot-hero'
  const homeLayout: UIThemeHomeLayout =
    input?.home_layout === 'classic' || input?.home_layout === 'chatbot-hero' || input?.home_layout === 'minimal'
      ? input.home_layout
      : fallback.home_layout || defaultHomeLayout

  const defaultShellLayout: UIThemeShellLayout = baseStyle === 'default' ? 'sidebar' : 'floating'
  const shellLayout: UIThemeShellLayout =
    input?.shell_layout === 'sidebar' || input?.shell_layout === 'floating' || input?.shell_layout === 'topnav'
      ? input.shell_layout
      : fallback.shell_layout || defaultShellLayout

  const defaultAuthLayout: UIThemeAuthLayout = baseStyle === 'silk-pastel' ? 'split' : 'centered'
  const authLayout: UIThemeAuthLayout =
    input?.auth_layout === 'centered' || input?.auth_layout === 'split'
      ? input.auth_layout
      : fallback.auth_layout || defaultAuthLayout

  const defaultContentWidth: UIThemeContentWidth = baseStyle === 'default' ? 'fluid' : 'contained'
  const contentWidth: UIThemeContentWidth =
    input?.content_width === 'fluid' || input?.content_width === 'contained'
      ? input.content_width
      : fallback.content_width || defaultContentWidth

  return {
    id: (input?.id || fallback.id).trim().slice(0, 64) || fallback.id,
    name: (input?.name || fallback.name).trim().slice(0, 60) || fallback.name,
    base_style: baseStyle,
    accent_color: accentColor,
    primary_button_style: btnStyle,
    radius_scale: radiusScale,
    surface_gradient: typeof input?.surface_gradient === 'boolean' ? input.surface_gradient : fallback.surface_gradient,
    glass_blur: typeof input?.glass_blur === 'boolean' ? input.glass_blur : fallback.glass_blur,
    default_color_mode: colorMode,
    home_layout: homeLayout,
    shell_layout: shellLayout,
    auth_layout: authLayout,
    content_width: contentWidth
  }
}

export function normalizeUIThemeConfig(input?: Partial<UIThemeConfig> | null): UIThemeConfig {
  if (!input) return getDefaultUIThemeConfig()
  const activeStyle = normalizeUIThemePreset(input.active_style, BUILTIN_UI_THEME_PRESETS[0])
  const activeTemplateId = (input.active_template_id || activeStyle.id || 'default').trim()
  const customTemplates: UIThemePreset[] = []
  const seen = new Set<string>()
  for (const tpl of input.custom_templates || []) {
    if (customTemplates.length >= 20) break
    const normalized = normalizeUIThemePreset(tpl, {
      ...BUILTIN_UI_THEME_PRESETS[1],
      id: `custom-${customTemplates.length + 1}`,
      name: `Custom ${customTemplates.length + 1}`
    })
    if (seen.has(normalized.id)) continue
    seen.add(normalized.id)
    customTemplates.push(normalized)
  }
  return {
    active_template_id: activeTemplateId,
    active_style: activeStyle,
    custom_templates: customTemplates
  }
}

export function cloneUIThemeConfig(cfg: UIThemeConfig): UIThemeConfig {
  return {
    active_template_id: cfg.active_template_id,
    active_style: { ...cfg.active_style },
    custom_templates: cfg.custom_templates.map((t) => ({ ...t }))
  }
}

function hexToRgb(hex: string): [number, number, number] {
  const clean = hex.replace('#', '')
  return [
    parseInt(clean.slice(0, 2), 16),
    parseInt(clean.slice(2, 4), 16),
    parseInt(clean.slice(4, 6), 16)
  ]
}

function mixRgb(a: [number, number, number], b: [number, number, number], ratio: number): [number, number, number] {
  return [
    Math.round(a[0] + (b[0] - a[0]) * ratio),
    Math.round(a[1] + (b[1] - a[1]) * ratio),
    Math.round(a[2] + (b[2] - a[2]) * ratio)
  ]
}

export function buildPrimaryColorScale(hex: string): Record<string, string> {
  const base = hexToRgb(isValidHexColor(hex) ? hex : '#14b8a6')
  const white: [number, number, number] = [255, 255, 255]
  const black: [number, number, number] = [10, 10, 16]
  const shades: Record<string, [number, number, number]> = {
    '50': mixRgb(base, white, 0.92),
    '100': mixRgb(base, white, 0.84),
    '200': mixRgb(base, white, 0.68),
    '300': mixRgb(base, white, 0.46),
    '400': mixRgb(base, white, 0.22),
    '500': base,
    '600': mixRgb(base, black, 0.14),
    '700': mixRgb(base, black, 0.28),
    '800': mixRgb(base, black, 0.42),
    '900': mixRgb(base, black, 0.56),
    '950': mixRgb(base, black, 0.72)
  }
  const out: Record<string, string> = {}
  for (const [k, rgb] of Object.entries(shades)) {
    out[k] = `${rgb[0]} ${rgb[1]} ${rgb[2]}`
  }
  return out
}

export function applyUIThemePreset(
  preset: UIThemePreset,
  options?: { respectSavedColorMode?: boolean; persistCache?: boolean; fullConfig?: UIThemeConfig | null }
): void {
  const clean = normalizeUIThemePreset(preset)
  activeUIThemePreset.value = clean

  if (typeof document === 'undefined') return
  const root = document.documentElement

  root.dataset.uiStyle = clean.base_style
  root.dataset.uiBtn = clean.primary_button_style
  root.dataset.uiRadius = clean.radius_scale
  root.dataset.uiGradient = clean.surface_gradient ? 'on' : 'off'
  root.dataset.uiGlass = clean.glass_blur ? 'on' : 'off'
  root.dataset.uiShell = clean.shell_layout
  root.dataset.uiWidth = clean.content_width

  const scale = buildPrimaryColorScale(clean.accent_color)
  for (const [shade, rgb] of Object.entries(scale)) {
    root.style.setProperty(`--color-primary-${shade}`, rgb)
  }
  root.style.setProperty('--ui-accent-hex', clean.accent_color)

  const respectSaved = options?.respectSavedColorMode !== false
  const savedTheme = typeof localStorage !== 'undefined' ? localStorage.getItem('theme') : null
  if (respectSaved && savedTheme) {
    root.classList.toggle('dark', savedTheme === 'dark')
  } else {
    if (clean.default_color_mode === 'dark') {
      root.classList.add('dark')
    } else if (clean.default_color_mode === 'light') {
      root.classList.remove('dark')
    } else if (typeof window !== 'undefined' && window.matchMedia) {
      root.classList.toggle('dark', window.matchMedia('(prefers-color-scheme: dark)').matches)
    }
  }

  if (options?.persistCache !== false && typeof localStorage !== 'undefined') {
    try {
      const payload = options?.fullConfig
        ? normalizeUIThemeConfig(options.fullConfig)
        : {
            active_template_id: clean.id,
            active_style: clean,
            custom_templates: []
          }
      localStorage.setItem(UI_THEME_CACHE_KEY, JSON.stringify(payload))
    } catch {
      // ignore storage quota errors
    }
  }
}

export function applyUIThemeConfig(
  config?: Partial<UIThemeConfig> | null,
  options?: { respectSavedColorMode?: boolean; persistCache?: boolean }
): void {
  const normalized = normalizeUIThemeConfig(config)
  applyUIThemePreset(normalized.active_style, {
    respectSavedColorMode: options?.respectSavedColorMode,
    persistCache: options?.persistCache,
    fullConfig: normalized
  })
}

export function applyCachedUITheme(): void {
  if (typeof localStorage === 'undefined') return
  try {
    const raw = localStorage.getItem(UI_THEME_CACHE_KEY)
    if (!raw) return
    const parsed = JSON.parse(raw) as Partial<UIThemeConfig>
    applyUIThemeConfig(parsed, { respectSavedColorMode: true, persistCache: false })
  } catch {
    // ignore corrupt cache
  }
}
