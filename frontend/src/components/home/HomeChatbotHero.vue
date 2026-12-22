<template>
  <div class="ui-auth-bg relative flex min-h-screen flex-col overflow-x-clip text-gray-900 dark:text-white">
    <!-- Floating Capsule Navigation Bar -->
    <header class="sticky top-0 z-30 px-4 pt-4 sm:px-6">
      <nav
        class="mx-auto flex max-w-5xl items-center justify-between gap-3 rounded-full border border-black/[0.08] bg-white/80 px-4 py-2.5 shadow-[0_8px_30px_rgba(32,24,64,0.06)] backdrop-blur-xl dark:border-white/10 dark:bg-[#17171f]/80"
      >
        <div class="flex min-w-0 items-center gap-2.5">
          <div class="flex h-8 w-8 shrink-0 items-center justify-center overflow-hidden rounded-full border border-black/[0.06] bg-white shadow-sm dark:border-white/10 dark:bg-dark-800">
            <img :src="siteLogo || '/logo.svg'" alt="Logo" class="h-full w-full object-contain" />
          </div>
          <span class="truncate text-sm font-semibold tracking-tight sm:text-base">{{ siteName }}</span>
        </div>

        <div class="flex shrink-0 items-center gap-1.5 sm:gap-2">
          <LocaleSwitcher />

          <a
            v-if="docUrl"
            :href="docUrl"
            target="_blank"
            rel="noopener noreferrer"
            class="hidden items-center gap-1.5 rounded-full px-3 py-1.5 text-xs font-medium text-gray-600 transition-colors hover:bg-black/[0.05] hover:text-gray-900 sm:inline-flex dark:text-gray-300 dark:hover:bg-white/10 dark:hover:text-white"
            :title="t('home.viewDocs')"
          >
            <Icon name="book" size="sm" />
            <span>{{ t('home.docs') }}</span>
          </a>

          <router-link
            v-if="showModelPlazaEntry"
            to="/model-plaza"
            class="hidden items-center gap-1.5 rounded-full px-3 py-1.5 text-xs font-medium text-gray-600 transition-colors hover:bg-black/[0.05] hover:text-gray-900 md:inline-flex dark:text-gray-300 dark:hover:bg-white/10 dark:hover:text-white"
            :title="t('nav.modelPlaza')"
          >
            <Icon name="grid" size="sm" />
            <span>{{ t('nav.modelPlaza') }}</span>
          </router-link>

          <button
            type="button"
            class="flex h-8 w-8 items-center justify-center rounded-full text-gray-500 transition-colors hover:bg-black/[0.05] hover:text-gray-900 dark:text-gray-300 dark:hover:bg-white/10 dark:hover:text-white"
            :title="isDark ? t('home.switchToLight') : t('home.switchToDark')"
            @click="$emit('toggle-theme')"
          >
            <Icon v-if="isDark" name="sun" size="sm" />
            <Icon v-else name="moon" size="sm" />
          </button>

          <router-link
            :to="isAuthenticated ? dashboardPath : '/login'"
            class="btn btn-primary !rounded-full !px-4 !py-1.5 text-xs font-semibold"
          >
            <span v-if="isAuthenticated && userInitial" class="mr-1 inline-flex h-4 w-4 items-center justify-center rounded-full bg-white/20 text-[10px]">
              {{ userInitial }}
            </span>
            {{ isAuthenticated ? t('home.dashboard') : t('home.login') }}
          </router-link>
        </div>
      </nav>
    </header>

    <!-- Centered Editorial Hero -->
    <main class="relative z-10 flex-1 px-4 pb-20 pt-14 sm:px-6 sm:pt-20">
      <div class="mx-auto max-w-5xl">
        <div class="mx-auto max-w-3xl text-center">
          <!-- Eyebrow Pill Tags -->
          <div class="mb-7 flex flex-wrap items-center justify-center gap-2">
            <span
              class="inline-flex items-center gap-1.5 rounded-full border border-black/[0.08] bg-white/75 px-3.5 py-1 text-xs font-medium text-gray-700 shadow-sm backdrop-blur-md dark:border-white/10 dark:bg-white/5 dark:text-gray-200"
            >
              <Icon name="swap" size="xs" class="text-primary-600 dark:text-primary-400" />
              {{ t('home.tags.subscriptionToApi') }}
            </span>
            <span
              class="inline-flex items-center gap-1.5 rounded-full border border-black/[0.08] bg-white/75 px-3.5 py-1 text-xs font-medium text-gray-700 shadow-sm backdrop-blur-md dark:border-white/10 dark:bg-white/5 dark:text-gray-200"
            >
              <Icon name="shield" size="xs" class="text-primary-600 dark:text-primary-400" />
              {{ t('home.tags.stickySession') }}
            </span>
            <span
              class="inline-flex items-center gap-1.5 rounded-full border border-black/[0.08] bg-white/75 px-3.5 py-1 text-xs font-medium text-gray-700 shadow-sm backdrop-blur-md dark:border-white/10 dark:bg-white/5 dark:text-gray-200"
            >
              <Icon name="chart" size="xs" class="text-primary-600 dark:text-primary-400" />
              {{ t('home.tags.realtimeBilling') }}
            </span>
          </div>

          <!-- Big Editorial Headline -->
          <h1 class="text-4xl font-bold tracking-tight text-gray-950 sm:text-6xl lg:text-[64px] lg:leading-[1.08] dark:text-white">
            {{ siteName }}
          </h1>
          <p class="mx-auto mt-5 max-w-2xl text-base leading-relaxed text-gray-600 sm:text-lg dark:text-gray-300">
            {{ siteSubtitle }}
          </p>

          <!-- Primary & Secondary Pill CTAs -->
          <div class="mt-9 flex flex-wrap items-center justify-center gap-3">
            <router-link
              :to="isAuthenticated ? dashboardPath : '/login'"
              class="btn btn-primary !rounded-full !px-7 !py-3 text-sm font-semibold sm:text-base"
            >
              {{ isAuthenticated ? t('home.goToDashboard') : t('home.getStarted') }}
              <Icon name="arrowRight" size="sm" :stroke-width="2" />
            </router-link>

            <a
              v-if="docUrl"
              :href="docUrl"
              target="_blank"
              rel="noopener noreferrer"
              class="btn btn-secondary !rounded-full !px-6 !py-3 text-sm font-medium sm:text-base"
            >
              <Icon name="book" size="sm" />
              {{ t('home.docs') }}
            </a>
            <router-link
              v-else-if="showModelPlazaEntry"
              to="/model-plaza"
              class="btn btn-secondary !rounded-full !px-6 !py-3 text-sm font-medium sm:text-base"
            >
              <Icon name="grid" size="sm" />
              {{ t('nav.modelPlaza') }}
            </router-link>
          </div>
        </div>

        <!-- Bento Showcase Grid -->
        <div class="mt-16 grid gap-4 md:grid-cols-3">
          <div class="card group p-6 transition-transform duration-200 hover:-translate-y-0.5">
            <div class="mb-4 inline-flex h-11 w-11 items-center justify-center rounded-2xl bg-primary-500/10 text-primary-600 dark:bg-primary-400/15 dark:text-primary-300">
              <Icon name="server" size="md" />
            </div>
            <h3 class="text-base font-semibold text-gray-900 dark:text-white">
              {{ t('home.features.unifiedGateway') }}
            </h3>
            <p class="mt-2 text-sm leading-relaxed text-gray-600 dark:text-gray-400">
              {{ t('home.features.unifiedGatewayDesc') }}
            </p>
          </div>

          <div class="card group p-6 transition-transform duration-200 hover:-translate-y-0.5">
            <div class="mb-4 inline-flex h-11 w-11 items-center justify-center rounded-2xl bg-primary-500/10 text-primary-600 dark:bg-primary-400/15 dark:text-primary-300">
              <Icon name="users" size="md" />
            </div>
            <h3 class="text-base font-semibold text-gray-900 dark:text-white">
              {{ t('home.features.multiAccount') }}
            </h3>
            <p class="mt-2 text-sm leading-relaxed text-gray-600 dark:text-gray-400">
              {{ t('home.features.multiAccountDesc') }}
            </p>
          </div>

          <div class="card group p-6 transition-transform duration-200 hover:-translate-y-0.5">
            <div class="mb-4 inline-flex h-11 w-11 items-center justify-center rounded-2xl bg-primary-500/10 text-primary-600 dark:bg-primary-400/15 dark:text-primary-300">
              <Icon name="chart" size="md" />
            </div>
            <h3 class="text-base font-semibold text-gray-900 dark:text-white">
              {{ t('home.features.balanceQuota') }}
            </h3>
            <p class="mt-2 text-sm leading-relaxed text-gray-600 dark:text-gray-400">
              {{ t('home.features.balanceQuotaDesc') }}
            </p>
          </div>
        </div>

        <!-- Compact Provider Strip Card -->
        <div class="card mt-6 p-6 sm:p-7">
          <div class="flex flex-col gap-5 sm:flex-row sm:items-center sm:justify-between">
            <div>
              <h2 class="text-base font-semibold text-gray-900 dark:text-white">
                {{ t('home.providers.title') }}
              </h2>
              <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">
                {{ t('home.providers.description') }}
              </p>
            </div>
            <div class="flex flex-wrap items-center gap-2">
              <span
                v-for="p in providers"
                :key="p.name"
                class="inline-flex items-center gap-2 rounded-full border border-black/[0.08] bg-white/80 px-3.5 py-1.5 text-xs font-medium text-gray-800 dark:border-white/10 dark:bg-white/5 dark:text-gray-200"
              >
                <span class="h-2 w-2 rounded-full" :style="{ backgroundColor: p.dot }"></span>
                {{ p.name }}
              </span>
            </div>
          </div>
        </div>
      </div>
    </main>

    <!-- Minimal Footer -->
    <footer class="relative z-10 border-t border-black/[0.06] px-6 py-6 dark:border-white/10">
      <div class="mx-auto flex max-w-5xl flex-col items-center justify-between gap-3 text-xs text-gray-500 sm:flex-row dark:text-gray-400">
        <p>&copy; {{ currentYear }} {{ siteName }}. {{ t('home.footer.allRightsReserved') }}</p>
        <div class="flex items-center gap-4">
          <a
            v-if="docUrl"
            :href="docUrl"
            target="_blank"
            rel="noopener noreferrer"
            class="transition-colors hover:text-gray-900 dark:hover:text-white"
          >
            {{ t('home.docs') }}
          </a>
          <a
            :href="githubUrl"
            target="_blank"
            rel="noopener noreferrer"
            class="transition-colors hover:text-gray-900 dark:hover:text-white"
          >
            GitHub
          </a>
        </div>
      </div>
    </footer>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import Icon from '@/components/icons/Icon.vue'

defineProps<{
  siteName: string
  siteLogo: string
  siteSubtitle: string
  docUrl: string
  githubUrl: string
  isDark: boolean
  isAuthenticated: boolean
  dashboardPath: string
  userInitial: string
  showModelPlazaEntry: boolean
  currentYear: number
}>()

defineEmits<{
  (e: 'toggle-theme'): void
}>()

const { t } = useI18n()

const providers = computed(() => [
  { name: t('home.providers.claude'), dot: '#f97316' },
  { name: 'GPT', dot: '#22c55e' },
  { name: t('home.providers.gemini'), dot: '#3b82f6' },
  { name: t('home.providers.antigravity'), dot: '#ec4899' }
])
</script>
