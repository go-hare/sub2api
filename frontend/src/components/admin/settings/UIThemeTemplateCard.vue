<template>
  <div class="card">
    <div
      class="flex flex-col gap-3 border-b border-gray-100 px-6 py-4 sm:flex-row sm:items-center sm:justify-between dark:border-dark-700"
    >
      <div>
        <div class="flex flex-wrap items-center gap-2">
          <h2 class="text-lg font-semibold text-gray-900 dark:text-white">
            {{ t("admin.settings.uiTheme.title") }}
          </h2>
          <span
            class="inline-flex items-center gap-1 rounded-full bg-primary-50 px-2.5 py-0.5 text-xs font-medium text-primary-700 dark:bg-primary-900/30 dark:text-primary-300"
          >
            <span class="h-1.5 w-1.5 rounded-full bg-primary-500"></span>
            {{ t("admin.settings.uiTheme.livePreviewBadge") }}
          </span>
        </div>
        <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
          {{ t("admin.settings.uiTheme.description") }}
        </p>
      </div>

      <div class="flex flex-wrap items-center gap-2">
        <input
          ref="importInputRef"
          type="file"
          accept=".json,application/json"
          class="hidden"
          @change="handleImportFile"
        />
        <button
          type="button"
          class="btn btn-secondary btn-sm"
          @click="triggerImport"
        >
          {{ t("admin.settings.uiTheme.importJson") }}
        </button>
        <button
          type="button"
          class="btn btn-secondary btn-sm"
          @click="handleExportJson"
        >
          {{ t("admin.settings.uiTheme.exportJson") }}
        </button>
        <button
          type="button"
          class="btn btn-ghost btn-sm"
          @click="resetToDefault"
        >
          {{ t("admin.settings.uiTheme.resetDefault") }}
        </button>
      </div>
    </div>

    <div class="space-y-6 p-6">
      <!-- Preset & Custom Template Gallery -->
      <div>
        <div class="mb-3 flex items-center justify-between">
          <h3 class="text-sm font-medium text-gray-800 dark:text-gray-200">
            {{ t("admin.settings.uiTheme.presetGallery") }}
          </h3>
          <span class="text-xs text-gray-500 dark:text-gray-400">
            {{ config.custom_templates.length }} / 20
          </span>
        </div>

        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
          <div
            v-for="item in allTemplates"
            :key="item.preset.id"
            role="button"
            tabindex="0"
            class="group relative cursor-pointer overflow-hidden rounded-xl border p-3 transition-all"
            :class="
              isTemplateActive(item.preset)
                ? 'border-primary-500 ring-2 ring-primary-500/20 dark:border-primary-400'
                : 'border-gray-200 hover:border-gray-300 dark:border-dark-700 dark:hover:border-dark-500'
            "
            @click="selectTemplate(item.preset)"
            @keydown.enter.prevent="selectTemplate(item.preset)"
            @keydown.space.prevent="selectTemplate(item.preset)"
          >
            <!-- Mini Live Swatch Preview (reflects shell_layout: sidebar | floating | topnav) -->
            <div
              class="relative mb-3 flex h-24 overflow-hidden border border-black/5 dark:border-white/10"
              :class="item.preset.shell_layout === 'topnav' ? 'flex-col' : item.preset.shell_layout === 'floating' ? 'gap-1.5 p-1.5' : ''"
              :style="previewShellStyle(item.preset)"
            >
              <!-- TopNav mini bar -->
              <div
                v-if="item.preset.shell_layout === 'topnav'"
                class="flex h-6 shrink-0 items-center justify-between border-b border-black/5 px-2 dark:border-white/10"
                :style="previewRailStyle(item.preset)"
              >
                <div class="flex items-center gap-1.5">
                  <div
                    class="h-2 w-5 rounded-full"
                    :style="{ backgroundColor: item.preset.accent_color }"
                  ></div>
                  <div class="h-1.5 w-6 rounded-full opacity-25" :style="previewInkStyle(item.preset)"></div>
                  <div class="h-1.5 w-6 rounded-full opacity-15" :style="previewInkStyle(item.preset)"></div>
                </div>
                <div
                  class="h-3.5 px-1.5 text-[8px] font-semibold leading-[14px]"
                  :style="previewPrimaryBtnStyle(item.preset)"
                >
                  CTA
                </div>
              </div>

              <!-- Sidebar mini rail (classic or floating) -->
              <div
                v-else
                class="flex w-1/4 flex-col gap-1.5 p-2"
                :class="item.preset.shell_layout === 'sidebar' ? 'border-r border-black/5 dark:border-white/10' : ''"
                :style="item.preset.shell_layout === 'floating' ? {} : previewRailStyle(item.preset)"
              >
                <div
                  class="h-2 w-8 rounded-full"
                  :style="{ backgroundColor: item.preset.accent_color }"
                ></div>
                <div
                  class="h-1.5 w-full rounded-full opacity-20"
                  :style="previewInkStyle(item.preset)"
                ></div>
                <div
                  class="h-1.5 w-3/4 rounded-full opacity-15"
                  :style="previewInkStyle(item.preset)"
                ></div>
              </div>

              <!-- Mini Main Content -->
              <div
                class="flex flex-1 flex-col justify-between p-2"
                :class="item.preset.shell_layout === 'floating' ? 'border border-black/5 dark:border-white/10' : ''"
                :style="item.preset.shell_layout === 'floating' ? previewCardStyle(item.preset) : {}"
              >
                <div v-if="item.preset.shell_layout !== 'topnav'" class="flex items-center justify-between">
                  <div
                    class="h-2 w-14 rounded-full opacity-25"
                    :style="previewInkStyle(item.preset)"
                  ></div>
                  <div
                    class="h-4 px-2 text-[9px] font-semibold leading-4"
                    :style="previewPrimaryBtnStyle(item.preset)"
                  >
                    CTA
                  </div>
                </div>
                <div
                  class="grid grid-cols-2 gap-1.5"
                  :class="item.preset.content_width === 'contained' && item.preset.shell_layout === 'topnav' ? 'mx-auto w-5/6' : ''"
                >
                  <div
                    class="h-9 border border-black/5 p-1.5 dark:border-white/10"
                    :style="previewCardStyle(item.preset)"
                  >
                    <div
                      class="h-1.5 w-8 rounded-full"
                      :style="{ backgroundColor: item.preset.accent_color, opacity: 0.7 }"
                    ></div>
                    <div
                      class="mt-1.5 h-2 w-10 rounded-full opacity-20"
                      :style="previewInkStyle(item.preset)"
                    ></div>
                  </div>
                  <div
                    class="h-9 border border-black/5 p-1.5 dark:border-white/10"
                    :style="previewCardStyle(item.preset)"
                  >
                    <div
                      class="h-1.5 w-6 rounded-full opacity-20"
                      :style="previewInkStyle(item.preset)"
                    ></div>
                    <div
                      class="mt-1.5 h-2 w-9 rounded-full opacity-15"
                      :style="previewInkStyle(item.preset)"
                    ></div>
                  </div>
                </div>
              </div>
            </div>

            <!-- Metadata row -->
            <div class="flex items-start justify-between gap-2">
              <div class="min-w-0">
                <div class="flex items-center gap-1.5">
                  <span
                    class="truncate text-sm font-semibold text-gray-900 dark:text-white"
                  >
                    {{ item.title }}
                  </span>
                  <span
                    v-if="isTemplateActive(item.preset)"
                    class="shrink-0 rounded-full bg-primary-100 px-1.5 py-0.5 text-[10px] font-semibold text-primary-700 dark:bg-primary-900/40 dark:text-primary-300"
                  >
                    {{ t("admin.settings.uiTheme.activeBadge") }}
                  </span>
                </div>
                <p
                  class="mt-0.5 truncate text-xs text-gray-500 dark:text-gray-400"
                >
                  {{ item.subtitle }}
                </p>
              </div>

              <div class="flex shrink-0 items-center gap-1">
                <span
                  class="rounded-md px-1.5 py-0.5 text-[10px] font-medium"
                  :class="
                    item.builtin
                      ? 'bg-gray-100 text-gray-600 dark:bg-dark-700 dark:text-gray-300'
                      : 'bg-violet-50 text-violet-700 dark:bg-violet-900/30 dark:text-violet-300'
                  "
                >
                  {{
                    item.builtin
                      ? t("admin.settings.uiTheme.builtinBadge")
                      : t("admin.settings.uiTheme.customBadge")
                  }}
                </span>
                <button
                  v-if="!item.builtin"
                  type="button"
                  class="rounded-md p-1 text-gray-400 transition-colors hover:bg-red-50 hover:text-red-600 dark:hover:bg-red-900/20 dark:hover:text-red-400"
                  :title="t('admin.settings.uiTheme.deleteTemplate')"
                  @click.stop="deleteCustomTemplate(item.preset.id)"
                >
                  <svg
                    class="h-3.5 w-3.5"
                    fill="none"
                    viewBox="0 0 24 24"
                    stroke="currentColor"
                    stroke-width="2"
                  >
                    <path
                      stroke-linecap="round"
                      stroke-linejoin="round"
                      d="M6 18L18 6M6 6l12 12"
                    />
                  </svg>
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Fine-grained Style Controls -->
      <div
        class="rounded-xl border border-gray-200/80 bg-gray-50/60 p-4 dark:border-dark-700 dark:bg-dark-800/40"
      >
        <h3 class="mb-4 text-sm font-semibold text-gray-900 dark:text-white">
          {{ t("admin.settings.uiTheme.customizeTitle") }}
        </h3>

        <div class="grid grid-cols-1 gap-5 md:grid-cols-2">
          <!-- Base Visual Style -->
          <div>
            <label
              class="mb-2 block text-xs font-medium text-gray-700 dark:text-gray-300"
            >
              {{ t("admin.settings.uiTheme.baseStyle") }}
            </label>
            <div class="grid grid-cols-3 gap-2">
              <button
                v-for="opt in baseStyleOptions"
                :key="opt.value"
                type="button"
                class="rounded-lg border px-2.5 py-2 text-xs font-medium transition-all"
                :class="
                  activeStyle.base_style === opt.value
                    ? 'border-primary-500 bg-primary-50 text-primary-700 dark:border-primary-400 dark:bg-primary-900/30 dark:text-primary-300'
                    : 'border-gray-200 bg-white text-gray-700 hover:bg-gray-50 dark:border-dark-600 dark:bg-dark-800 dark:text-gray-300'
                "
                @click="updateStyleField('base_style', opt.value)"
              >
                {{ opt.label }}
              </button>
            </div>
          </div>

          <!-- Primary Button Style -->
          <div>
            <label
              class="mb-2 block text-xs font-medium text-gray-700 dark:text-gray-300"
            >
              {{ t("admin.settings.uiTheme.primaryButtonStyle") }}
            </label>
            <div class="grid grid-cols-2 gap-2">
              <button
                v-for="opt in buttonStyleOptions"
                :key="opt.value"
                type="button"
                class="rounded-lg border px-3 py-2 text-xs font-medium transition-all"
                :class="
                  activeStyle.primary_button_style === opt.value
                    ? 'border-primary-500 bg-primary-50 text-primary-700 dark:border-primary-400 dark:bg-primary-900/30 dark:text-primary-300'
                    : 'border-gray-200 bg-white text-gray-700 hover:bg-gray-50 dark:border-dark-600 dark:bg-dark-800 dark:text-gray-300'
                "
                @click="updateStyleField('primary_button_style', opt.value)"
              >
                {{ opt.label }}
              </button>
            </div>
          </div>

          <!-- Accent Color Picker + Swatches -->
          <div>
            <label
              class="mb-2 block text-xs font-medium text-gray-700 dark:text-gray-300"
            >
              {{ t("admin.settings.uiTheme.accentColor") }}
            </label>
            <div class="flex flex-wrap items-center gap-2.5">
              <label
                class="relative flex h-9 w-9 cursor-pointer items-center justify-center overflow-hidden rounded-lg border border-gray-300 shadow-sm dark:border-dark-600"
                :style="{ backgroundColor: activeStyle.accent_color }"
              >
                <input
                  type="color"
                  class="absolute inset-0 h-full w-full cursor-pointer opacity-0"
                  :value="activeStyle.accent_color"
                  @input="onAccentColorInput"
                />
              </label>
              <input
                type="text"
                class="input w-28 font-mono text-xs"
                :value="hexDraft"
                maxlength="7"
                placeholder="#5b47c9"
                @input="onHexTextInput"
                @blur="syncHexDraft"
              />
              <div class="flex items-center gap-1.5">
                <button
                  v-for="swatch in QUICK_ACCENT_COLORS"
                  :key="swatch.hex"
                  type="button"
                  class="h-6 w-6 rounded-full border transition-transform hover:scale-110"
                  :class="
                    activeStyle.accent_color.toLowerCase() === swatch.hex
                      ? 'border-gray-900 ring-2 ring-gray-900/20 dark:border-white dark:ring-white/30'
                      : 'border-black/15 dark:border-white/20'
                  "
                  :style="{ backgroundColor: swatch.hex }"
                  :title="swatch.label"
                  @click="setAccentColor(swatch.hex)"
                />
              </div>
            </div>
          </div>

          <!-- Radius Scale -->
          <div>
            <label
              class="mb-2 block text-xs font-medium text-gray-700 dark:text-gray-300"
            >
              {{ t("admin.settings.uiTheme.radiusScale") }}
            </label>
            <div class="grid grid-cols-3 gap-2">
              <button
                v-for="opt in radiusScaleOptions"
                :key="opt.value"
                type="button"
                class="rounded-lg border px-2.5 py-2 text-xs font-medium transition-all"
                :class="
                  activeStyle.radius_scale === opt.value
                    ? 'border-primary-500 bg-primary-50 text-primary-700 dark:border-primary-400 dark:bg-primary-900/30 dark:text-primary-300'
                    : 'border-gray-200 bg-white text-gray-700 hover:bg-gray-50 dark:border-dark-600 dark:bg-dark-800 dark:text-gray-300'
                "
                @click="updateStyleField('radius_scale', opt.value)"
              >
                {{ opt.label }}
              </button>
            </div>
          </div>

          <!-- Default Color Mode -->
          <div>
            <label
              class="mb-2 block text-xs font-medium text-gray-700 dark:text-gray-300"
            >
              {{ t("admin.settings.uiTheme.defaultColorMode") }}
            </label>
            <div class="grid grid-cols-3 gap-2">
              <button
                v-for="opt in colorModeOptions"
                :key="opt.value"
                type="button"
                class="rounded-lg border px-2.5 py-2 text-xs font-medium transition-all"
                :class="
                  activeStyle.default_color_mode === opt.value
                    ? 'border-primary-500 bg-primary-50 text-primary-700 dark:border-primary-400 dark:bg-primary-900/30 dark:text-primary-300'
                    : 'border-gray-200 bg-white text-gray-700 hover:bg-gray-50 dark:border-dark-600 dark:bg-dark-800 dark:text-gray-300'
                "
                @click="updateStyleField('default_color_mode', opt.value)"
              >
                {{ opt.label }}
              </button>
            </div>
          </div>

          <!-- Surface Gradient & Glass Blur Toggles -->
          <div class="flex flex-col justify-center gap-3">
            <div class="flex items-center justify-between gap-3">
              <div>
                <div class="text-xs font-medium text-gray-800 dark:text-gray-200">
                  {{ t("admin.settings.uiTheme.surfaceGradient") }}
                </div>
                <p class="text-[11px] text-gray-500 dark:text-gray-400">
                  {{ t("admin.settings.uiTheme.surfaceGradientHint") }}
                </p>
              </div>
              <Toggle
                :model-value="activeStyle.surface_gradient"
                @update:model-value="(v) => updateStyleField('surface_gradient', v)"
              />
            </div>

            <div class="flex items-center justify-between gap-3">
              <div>
                <div class="text-xs font-medium text-gray-800 dark:text-gray-200">
                  {{ t("admin.settings.uiTheme.glassBlur") }}
                </div>
                <p class="text-[11px] text-gray-500 dark:text-gray-400">
                  {{ t("admin.settings.uiTheme.glassBlurHint") }}
                </p>
              </div>
              <Toggle
                :model-value="activeStyle.glass_blur"
                @update:model-value="(v) => updateStyleField('glass_blur', v)"
              />
            </div>
          </div>
        </div>

        <!-- Layout Template Controls -->
        <div class="mt-5 border-t border-gray-200/80 pt-5 dark:border-dark-700">
          <h4 class="mb-3 text-xs font-semibold uppercase tracking-wider text-gray-500 dark:text-gray-400">
            {{ t("admin.settings.uiTheme.layoutSectionTitle") }}
          </h4>
          <div class="grid grid-cols-1 gap-5 md:grid-cols-2">
            <!-- Console Shell Layout -->
            <div>
              <label class="mb-2 block text-xs font-medium text-gray-700 dark:text-gray-300">
                {{ t("admin.settings.uiTheme.shellLayout") }}
              </label>
              <div class="grid grid-cols-3 gap-2">
                <button
                  v-for="opt in shellLayoutOptions"
                  :key="opt.value"
                  type="button"
                  class="rounded-lg border px-2.5 py-2 text-xs font-medium transition-all"
                  :class="
                    activeStyle.shell_layout === opt.value
                      ? 'border-primary-500 bg-primary-50 text-primary-700 dark:border-primary-400 dark:bg-primary-900/30 dark:text-primary-300'
                      : 'border-gray-200 bg-white text-gray-700 hover:bg-gray-50 dark:border-dark-600 dark:bg-dark-800 dark:text-gray-300'
                  "
                  @click="updateStyleField('shell_layout', opt.value)"
                >
                  {{ opt.label }}
                </button>
              </div>
            </div>

            <!-- Home Page Layout -->
            <div>
              <label class="mb-2 block text-xs font-medium text-gray-700 dark:text-gray-300">
                {{ t("admin.settings.uiTheme.homeLayout") }}
              </label>
              <div class="grid grid-cols-3 gap-2">
                <button
                  v-for="opt in homeLayoutOptions"
                  :key="opt.value"
                  type="button"
                  class="rounded-lg border px-2.5 py-2 text-xs font-medium transition-all"
                  :class="
                    activeStyle.home_layout === opt.value
                      ? 'border-primary-500 bg-primary-50 text-primary-700 dark:border-primary-400 dark:bg-primary-900/30 dark:text-primary-300'
                      : 'border-gray-200 bg-white text-gray-700 hover:bg-gray-50 dark:border-dark-600 dark:bg-dark-800 dark:text-gray-300'
                  "
                  @click="updateStyleField('home_layout', opt.value)"
                >
                  {{ opt.label }}
                </button>
              </div>
            </div>

            <!-- Auth Page Layout -->
            <div>
              <label class="mb-2 block text-xs font-medium text-gray-700 dark:text-gray-300">
                {{ t("admin.settings.uiTheme.authLayout") }}
              </label>
              <div class="grid grid-cols-2 gap-2">
                <button
                  v-for="opt in authLayoutOptions"
                  :key="opt.value"
                  type="button"
                  class="rounded-lg border px-3 py-2 text-xs font-medium transition-all"
                  :class="
                    activeStyle.auth_layout === opt.value
                      ? 'border-primary-500 bg-primary-50 text-primary-700 dark:border-primary-400 dark:bg-primary-900/30 dark:text-primary-300'
                      : 'border-gray-200 bg-white text-gray-700 hover:bg-gray-50 dark:border-dark-600 dark:bg-dark-800 dark:text-gray-300'
                  "
                  @click="updateStyleField('auth_layout', opt.value)"
                >
                  {{ opt.label }}
                </button>
              </div>
            </div>

            <!-- Content Width -->
            <div>
              <label class="mb-2 block text-xs font-medium text-gray-700 dark:text-gray-300">
                {{ t("admin.settings.uiTheme.contentWidth") }}
              </label>
              <div class="grid grid-cols-2 gap-2">
                <button
                  v-for="opt in contentWidthOptions"
                  :key="opt.value"
                  type="button"
                  class="rounded-lg border px-3 py-2 text-xs font-medium transition-all"
                  :class="
                    activeStyle.content_width === opt.value
                      ? 'border-primary-500 bg-primary-50 text-primary-700 dark:border-primary-400 dark:bg-primary-900/30 dark:text-primary-300'
                      : 'border-gray-200 bg-white text-gray-700 hover:bg-gray-50 dark:border-dark-600 dark:bg-dark-800 dark:text-gray-300'
                  "
                  @click="updateStyleField('content_width', opt.value)"
                >
                  {{ opt.label }}
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Save as Custom Template -->
      <div
        class="flex flex-col gap-3 rounded-xl border border-dashed border-gray-300 p-4 sm:flex-row sm:items-center sm:justify-between dark:border-dark-600"
      >
        <div class="min-w-0 flex-1">
          <div class="text-xs font-semibold text-gray-800 dark:text-gray-200">
            {{ t("admin.settings.uiTheme.saveAsTemplateTitle") }}
          </div>
          <p class="mt-0.5 text-xs text-gray-500 dark:text-gray-400">
            {{ t("admin.settings.uiTheme.maxTemplatesHint") }}
          </p>
        </div>
        <div class="flex w-full items-center gap-2 sm:w-auto">
          <input
            v-model="newTemplateName"
            type="text"
            class="input flex-1 text-sm sm:w-52"
            maxlength="60"
            :placeholder="t('admin.settings.uiTheme.customNamePlaceholder')"
            @keydown.enter.prevent="saveCurrentAsCustomTemplate"
          />
          <button
            type="button"
            class="btn btn-primary btn-sm shrink-0"
            @click="saveCurrentAsCustomTemplate"
          >
            {{ t("admin.settings.uiTheme.saveAsTemplateBtn") }}
          </button>
        </div>
      </div>

      <p class="text-xs text-gray-500 dark:text-gray-400">
        {{ t("admin.settings.uiTheme.saveReminder") }}
      </p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onUnmounted, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import Toggle from "@/components/common/Toggle.vue";
import { useAppStore } from "@/stores/app";
import {
  BUILTIN_UI_THEME_PRESETS,
  QUICK_ACCENT_COLORS,
  applyUIThemeConfig,
  applyUIThemePreset,
  cloneUIThemeConfig,
  getDefaultUIThemeConfig,
  isValidHexColor,
  normalizeUIThemeConfig,
  normalizeUIThemePreset,
  type UIThemeAuthLayout,
  type UIThemeBaseStyle,
  type UIThemeButtonStyle,
  type UIThemeColorMode,
  type UIThemeConfig,
  type UIThemeContentWidth,
  type UIThemeHomeLayout,
  type UIThemePreset,
  type UIThemeRadiusScale,
  type UIThemeShellLayout,
} from "@/utils/uiTheme";

const props = defineProps<{
  modelValue?: UIThemeConfig | null;
}>();

const emit = defineEmits<{
  (e: "update:modelValue", value: UIThemeConfig): void;
}>();

const { t } = useI18n();
const appStore = useAppStore();

const importInputRef = ref<HTMLInputElement | null>(null);
const newTemplateName = ref("");
const hasPreviewed = ref(false);

const config = computed(() => normalizeUIThemeConfig(props.modelValue));
const activeStyle = computed(() => config.value.active_style);
const hexDraft = ref(activeStyle.value.accent_color);

watch(
  () => activeStyle.value.accent_color,
  (val) => {
    hexDraft.value = val;
  },
);

const builtinMeta: Record<string, { titleKey: string; descKey: string }> = {
  default: {
    titleKey: "admin.settings.uiTheme.presetDefaultName",
    descKey: "admin.settings.uiTheme.presetDefaultDesc",
  },
  "silk-pastel": {
    titleKey: "admin.settings.uiTheme.presetSilkPastelName",
    descKey: "admin.settings.uiTheme.presetSilkPastelDesc",
  },
  "silk-pure": {
    titleKey: "admin.settings.uiTheme.presetSilkPureName",
    descKey: "admin.settings.uiTheme.presetSilkPureDesc",
  },
  "topbar-clean": {
    titleKey: "admin.settings.uiTheme.presetTopbarCleanName",
    descKey: "admin.settings.uiTheme.presetTopbarCleanDesc",
  },
};

const allTemplates = computed(() => {
  const builtins = BUILTIN_UI_THEME_PRESETS.map((preset) => ({
    preset,
    builtin: true,
    title: builtinMeta[preset.id]
      ? t(builtinMeta[preset.id].titleKey)
      : preset.name,
    subtitle: builtinMeta[preset.id]
      ? t(builtinMeta[preset.id].descKey)
      : `${preset.base_style} · ${preset.accent_color}`,
  }));

  const customs = config.value.custom_templates.map((preset) => ({
    preset,
    builtin: false,
    title: preset.name,
    subtitle: `${preset.base_style} · ${preset.accent_color}`,
  }));

  return [...builtins, ...customs];
});

const baseStyleOptions = computed<
  Array<{ value: UIThemeBaseStyle; label: string }>
>(() => [
  { value: "default", label: t("admin.settings.uiTheme.baseStyleDefault") },
  {
    value: "silk-pastel",
    label: t("admin.settings.uiTheme.baseStyleSilkPastel"),
  },
  { value: "silk-pure", label: t("admin.settings.uiTheme.baseStyleSilkPure") },
]);

const buttonStyleOptions = computed<
  Array<{ value: UIThemeButtonStyle; label: string }>
>(() => [
  { value: "inverse", label: t("admin.settings.uiTheme.btnInverse") },
  { value: "accent", label: t("admin.settings.uiTheme.btnAccent") },
]);

const radiusScaleOptions = computed<
  Array<{ value: UIThemeRadiusScale; label: string }>
>(() => [
  { value: "compact", label: t("admin.settings.uiTheme.radiusCompact") },
  { value: "standard", label: t("admin.settings.uiTheme.radiusStandard") },
  { value: "silk", label: t("admin.settings.uiTheme.radiusSilk") },
]);

const colorModeOptions = computed<
  Array<{ value: UIThemeColorMode; label: string }>
>(() => [
  { value: "system", label: t("admin.settings.uiTheme.modeSystem") },
  { value: "light", label: t("admin.settings.uiTheme.modeLight") },
  { value: "dark", label: t("admin.settings.uiTheme.modeDark") },
]);

const shellLayoutOptions = computed<
  Array<{ value: UIThemeShellLayout; label: string }>
>(() => [
  { value: "sidebar", label: t("admin.settings.uiTheme.shellSidebar") },
  { value: "floating", label: t("admin.settings.uiTheme.shellFloating") },
  { value: "topnav", label: t("admin.settings.uiTheme.shellTopnav") },
]);

const homeLayoutOptions = computed<
  Array<{ value: UIThemeHomeLayout; label: string }>
>(() => [
  { value: "classic", label: t("admin.settings.uiTheme.homeClassic") },
  { value: "chatbot-hero", label: t("admin.settings.uiTheme.homeChatbotHero") },
  { value: "minimal", label: t("admin.settings.uiTheme.homeMinimal") },
]);

const authLayoutOptions = computed<
  Array<{ value: UIThemeAuthLayout; label: string }>
>(() => [
  { value: "centered", label: t("admin.settings.uiTheme.authCentered") },
  { value: "split", label: t("admin.settings.uiTheme.authSplit") },
]);

const contentWidthOptions = computed<
  Array<{ value: UIThemeContentWidth; label: string }>
>(() => [
  { value: "fluid", label: t("admin.settings.uiTheme.widthFluid") },
  { value: "contained", label: t("admin.settings.uiTheme.widthContained") },
]);

function emitAndPreview(next: UIThemeConfig) {
  const normalized = normalizeUIThemeConfig(next);
  emit("update:modelValue", normalized);
  hasPreviewed.value = true;
  applyUIThemePreset(normalized.active_style, {
    respectSavedColorMode: false,
    persistCache: false,
    fullConfig: normalized,
  });
}

function isTemplateActive(preset: UIThemePreset): boolean {
  return config.value.active_template_id === preset.id;
}

function selectTemplate(preset: UIThemePreset) {
  const next = cloneUIThemeConfig(config.value);
  next.active_template_id = preset.id;
  next.active_style = { ...preset };
  emitAndPreview(next);
}

function updateStyleField<K extends keyof UIThemePreset>(
  key: K,
  value: UIThemePreset[K],
) {
  const next = cloneUIThemeConfig(config.value);
  next.active_style = {
    ...next.active_style,
    [key]: value,
  };
  if (key === "base_style") {
    if (value === "silk-pastel") {
      next.active_style.surface_gradient = true;
    } else if (value === "silk-pure") {
      next.active_style.surface_gradient = false;
    }
  }
  emitAndPreview(next);
}

function setAccentColor(hex: string) {
  hexDraft.value = hex;
  updateStyleField("accent_color", hex);
}

function onAccentColorInput(event: Event) {
  const value = (event.target as HTMLInputElement).value;
  if (isValidHexColor(value)) {
    setAccentColor(value.toLowerCase());
  }
}

function onHexTextInput(event: Event) {
  const value = (event.target as HTMLInputElement).value.trim();
  hexDraft.value = value;
  if (isValidHexColor(value)) {
    updateStyleField("accent_color", value.toLowerCase());
  }
}

function syncHexDraft() {
  hexDraft.value = activeStyle.value.accent_color;
}

function saveCurrentAsCustomTemplate() {
  const name = newTemplateName.value.trim();
  if (!name) {
    appStore.showError(t("admin.settings.uiTheme.nameRequired"));
    return;
  }

  const next = cloneUIThemeConfig(config.value);
  const existingIdx = next.custom_templates.findIndex(
    (tpl) => tpl.name.toLowerCase() === name.toLowerCase(),
  );
  const id =
    existingIdx >= 0
      ? next.custom_templates[existingIdx].id
      : `custom-${Date.now().toString(36)}`;

  const savedPreset: UIThemePreset = {
    ...next.active_style,
    id,
    name,
  };

  if (existingIdx >= 0) {
    next.custom_templates.splice(existingIdx, 1, savedPreset);
  } else {
    if (next.custom_templates.length >= 20) {
      appStore.showError(t("admin.settings.uiTheme.maxTemplatesHint"));
      return;
    }
    next.custom_templates.push(savedPreset);
  }

  next.active_template_id = savedPreset.id;
  next.active_style = { ...savedPreset };
  newTemplateName.value = "";
  emitAndPreview(next);
  appStore.showSuccess(t("admin.settings.uiTheme.templateSaved"));
}

function deleteCustomTemplate(id: string) {
  const next = cloneUIThemeConfig(config.value);
  next.custom_templates = next.custom_templates.filter((tpl) => tpl.id !== id);
  if (next.active_template_id === id) {
    next.active_template_id = BUILTIN_UI_THEME_PRESETS[0].id;
    next.active_style = { ...BUILTIN_UI_THEME_PRESETS[0] };
  }
  emitAndPreview(next);
  appStore.showSuccess(t("admin.settings.uiTheme.templateDeleted"));
}

function resetToDefault() {
  const next = cloneUIThemeConfig(config.value);
  next.active_template_id = BUILTIN_UI_THEME_PRESETS[0].id;
  next.active_style = { ...BUILTIN_UI_THEME_PRESETS[0] };
  emitAndPreview(next);
}

function handleExportJson() {
  try {
    const payload = JSON.stringify(config.value, null, 2);
    const blob = new Blob([payload], { type: "application/json" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = `sub2api-ui-theme-${config.value.active_template_id || "custom"}.json`;
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
    URL.revokeObjectURL(url);
    appStore.showSuccess(t("admin.settings.uiTheme.exportSuccess"));
  } catch {
    appStore.showError(t("admin.settings.uiTheme.importError"));
  }
}

function triggerImport() {
  importInputRef.value?.click();
}

async function handleImportFile(event: Event) {
  const input = event.target as HTMLInputElement;
  const file = input.files?.[0];
  input.value = "";
  if (!file) return;

  try {
    const text = await file.text();
    const parsed = JSON.parse(text);
    if (!parsed || typeof parsed !== "object") {
      throw new Error("invalid json");
    }
    // Support importing either a full UIThemeConfig or a single UIThemePreset
    let next: UIThemeConfig;
    if ("active_style" in parsed) {
      next = normalizeUIThemeConfig(parsed as Partial<UIThemeConfig>);
    } else if ("base_style" in parsed || "accent_color" in parsed) {
      const merged = cloneUIThemeConfig(config.value);
      const importedPreset = normalizeUIThemePreset(
        parsed as Partial<UIThemePreset>,
        {
          ...BUILTIN_UI_THEME_PRESETS[1],
          id: `imported-${Date.now().toString(36)}`,
          name: "Imported Template",
        },
      );
      merged.active_template_id = importedPreset.id;
      merged.active_style = importedPreset;
      next = merged;
    } else {
      throw new Error("unrecognized format");
    }
    emitAndPreview(next);
    appStore.showSuccess(t("admin.settings.uiTheme.importSuccess"));
  } catch {
    appStore.showError(t("admin.settings.uiTheme.importError"));
  }
}

function previewRadius(scale: UIThemeRadiusScale): string {
  if (scale === "compact") return "6px";
  if (scale === "silk") return "14px";
  return "10px";
}

function previewShellStyle(preset: UIThemePreset): Record<string, string> {
  const isDark = preset.default_color_mode === "dark";
  let background = isDark ? "#0f172a" : "#f9fafb";
  if (preset.base_style === "silk-pastel" && preset.surface_gradient) {
    background = isDark
      ? "linear-gradient(135deg, #17161e 0%, #14141a 52%, #12141c 100%)"
      : "linear-gradient(135deg, #fff5ef 0%, #fff4f7 36%, #f8f3fd 68%, #f1f3ff 100%)";
  } else if (preset.base_style === "silk-pure") {
    background = isDark ? "#121216" : "#ffffff";
  }
  return {
    background,
    borderRadius: previewRadius(preset.radius_scale),
  };
}

function previewRailStyle(preset: UIThemePreset): Record<string, string> {
  const isDark = preset.default_color_mode === "dark";
  let background = isDark ? "#1e293b" : "#ffffff";
  if (preset.base_style === "silk-pastel" && preset.surface_gradient) {
    background = isDark
      ? "linear-gradient(180deg, #1c1822 0%, #191724 52%, #141826 100%)"
      : "linear-gradient(180deg, #fff0e7 0%, #feeef2 38%, #f4edfc 72%, #eaedff 100%)";
  } else if (preset.base_style === "silk-pure") {
    background = isDark ? "#18181d" : "#f7f7f9";
  }
  return { background };
}

function previewCardStyle(preset: UIThemePreset): Record<string, string> {
  const isDark = preset.default_color_mode === "dark";
  return {
    backgroundColor: isDark
      ? "rgba(255, 255, 255, 0.06)"
      : "rgba(255, 255, 255, 0.9)",
    borderRadius: preset.radius_scale === "silk" ? "10px" : "6px",
  };
}

function previewPrimaryBtnStyle(preset: UIThemePreset): Record<string, string> {
  const isDark = preset.default_color_mode === "dark";
  const isInverse = preset.primary_button_style === "inverse";
  return {
    backgroundColor: isInverse
      ? isDark
        ? "#f4f4f6"
        : "#141414"
      : preset.accent_color,
    color: isInverse ? (isDark ? "#141414" : "#ffffff") : "#ffffff",
    borderRadius: preset.radius_scale === "silk" ? "9999px" : "6px",
  };
}

function previewInkStyle(preset: UIThemePreset): Record<string, string> {
  const isDark = preset.default_color_mode === "dark";
  return {
    backgroundColor: isDark ? "#f4f4f6" : "#141414",
  };
}

onUnmounted(() => {
  if (hasPreviewed.value) {
    applyUIThemeConfig(
      appStore.cachedPublicSettings?.ui_theme_config ??
        getDefaultUIThemeConfig(),
      { respectSavedColorMode: true, persistCache: false },
    );
  }
});
</script>
