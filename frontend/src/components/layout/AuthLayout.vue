<template>
  <div class="relative flex min-h-screen items-center justify-center overflow-hidden p-4 sm:p-6">
    <!-- Background -->
    <div
      class="ui-auth-bg absolute inset-0 bg-gradient-to-br from-gray-50 via-primary-50/30 to-gray-100 dark:from-dark-950 dark:via-dark-900 dark:to-dark-950"
    ></div>

    <!-- Decorative Elements -->
    <div class="ui-auth-grid pointer-events-none absolute inset-0 overflow-hidden">
      <div
        class="absolute -right-40 -top-40 h-80 w-80 rounded-full bg-primary-400/20 blur-3xl"
      ></div>
      <div
        class="absolute -bottom-40 -left-40 h-80 w-80 rounded-full bg-primary-500/15 blur-3xl"
      ></div>
      <div
        class="absolute left-1/2 top-1/2 h-96 w-96 -translate-x-1/2 -translate-y-1/2 rounded-full bg-primary-300/10 blur-3xl"
      ></div>
      <div
        class="absolute inset-0 bg-[linear-gradient(rgba(20,184,166,0.03)_1px,transparent_1px),linear-gradient(90deg,rgba(20,184,166,0.03)_1px,transparent_1px)] bg-[size:64px_64px]"
      ></div>
    </div>

    <!-- Split Layout (Desktop 2-column showcase + form) -->
    <div
      v-if="isSplitLayout"
      class="relative z-10 mx-auto grid w-full max-w-5xl items-center gap-8 lg:grid-cols-12 lg:gap-12"
    >
      <!-- Left Brand Showcase -->
      <div class="hidden flex-col justify-between lg:col-span-6 lg:flex">
        <div v-if="settingsLoaded">
          <div
            class="mb-6 inline-flex h-14 w-14 items-center justify-center overflow-hidden rounded-2xl border border-black/[0.08] bg-white/90 shadow-md dark:border-white/10 dark:bg-dark-800"
          >
            <img :src="siteLogo || '/logo.svg'" alt="Logo" class="h-full w-full object-contain" />
          </div>
          <h1 class="text-4xl font-bold tracking-tight text-gray-950 xl:text-5xl dark:text-white">
            {{ siteName }}
          </h1>
          <p class="mt-4 max-w-md text-base leading-relaxed text-gray-600 dark:text-gray-300">
            {{ siteSubtitle }}
          </p>

          <div class="mt-8 flex flex-wrap gap-2.5">
            <span
              class="inline-flex items-center gap-2 rounded-full border border-black/[0.08] bg-white/75 px-4 py-1.5 text-xs font-medium text-gray-700 shadow-sm backdrop-blur-md dark:border-white/10 dark:bg-white/5 dark:text-gray-200"
            >
              <span class="h-1.5 w-1.5 rounded-full bg-primary-500"></span>
              {{ t('home.tags.subscriptionToApi') }}
            </span>
            <span
              class="inline-flex items-center gap-2 rounded-full border border-black/[0.08] bg-white/75 px-4 py-1.5 text-xs font-medium text-gray-700 shadow-sm backdrop-blur-md dark:border-white/10 dark:bg-white/5 dark:text-gray-200"
            >
              <span class="h-1.5 w-1.5 rounded-full bg-primary-500"></span>
              {{ t('home.tags.stickySession') }}
            </span>
            <span
              class="inline-flex items-center gap-2 rounded-full border border-black/[0.08] bg-white/75 px-4 py-1.5 text-xs font-medium text-gray-700 shadow-sm backdrop-blur-md dark:border-white/10 dark:bg-white/5 dark:text-gray-200"
            >
              <span class="h-1.5 w-1.5 rounded-full bg-primary-500"></span>
              {{ t('home.tags.realtimeBilling') }}
            </span>
          </div>
        </div>

        <p class="mt-12 text-xs text-gray-500 dark:text-gray-400">
          &copy; {{ currentYear }} {{ siteName }}. All rights reserved.
        </p>
      </div>

      <!-- Right Form Card -->
      <div class="mx-auto w-full max-w-md lg:col-span-6 lg:max-w-none">
        <div class="mb-6 text-center lg:hidden">
          <template v-if="settingsLoaded">
            <div
              class="mb-3 inline-flex h-14 w-14 items-center justify-center overflow-hidden rounded-2xl shadow-md"
            >
              <img :src="siteLogo || '/logo.svg'" alt="Logo" class="h-full w-full object-contain" />
            </div>
            <h1 class="text-gradient text-2xl font-bold">{{ siteName }}</h1>
            <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">{{ siteSubtitle }}</p>
          </template>
        </div>

        <div class="card-glass rounded-3xl p-7 shadow-glass sm:p-9">
          <slot />
        </div>

        <div class="mt-5 text-center text-sm">
          <slot name="footer" />
        </div>

        <div class="mt-6 text-center text-xs text-gray-400 lg:hidden dark:text-dark-500">
          &copy; {{ currentYear }} {{ siteName }}. All rights reserved.
        </div>
      </div>
    </div>

    <!-- Centered Layout (Default) -->
    <div v-else class="relative z-10 w-full max-w-md">
      <!-- Logo/Brand -->
      <div class="mb-8 text-center">
        <template v-if="settingsLoaded">
          <div
            class="mb-4 inline-flex h-16 w-16 items-center justify-center overflow-hidden rounded-2xl shadow-lg shadow-primary-500/30"
          >
            <img :src="siteLogo || '/logo.svg'" alt="Logo" class="h-full w-full object-contain" />
          </div>
          <h1 class="text-gradient mb-2 text-3xl font-bold">
            {{ siteName }}
          </h1>
          <p class="text-sm text-gray-500 dark:text-dark-400">
            {{ siteSubtitle }}
          </p>
        </template>
      </div>

      <!-- Card Container -->
      <div class="card-glass rounded-2xl p-8 shadow-glass">
        <slot />
      </div>

      <!-- Footer Links -->
      <div class="mt-6 text-center text-sm">
        <slot name="footer" />
      </div>

      <!-- Copyright -->
      <div class="mt-8 text-center text-xs text-gray-400 dark:text-dark-500">
        &copy; {{ currentYear }} {{ siteName }}. All rights reserved.
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores'
import { sanitizeUrl } from '@/utils/url'
import { activeUIThemePreset } from '@/utils/uiTheme'

const { t } = useI18n()
const appStore = useAppStore()

const siteName = computed(() => appStore.siteName || 'Sub2API')
const siteLogo = computed(() => sanitizeUrl(appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
const siteSubtitle = computed(() => appStore.cachedPublicSettings?.site_subtitle || 'Subscription to API Conversion Platform')
const settingsLoaded = computed(() => appStore.publicSettingsLoaded)
const isSplitLayout = computed(() => activeUIThemePreset.value.auth_layout === 'split')

const currentYear = computed(() => new Date().getFullYear())

onMounted(() => {
  appStore.fetchPublicSettings()
})
</script>

<style scoped>
.text-gradient {
  @apply bg-gradient-to-r from-primary-600 to-primary-500 bg-clip-text text-transparent;
}
</style>
