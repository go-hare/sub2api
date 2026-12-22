<template>
  <div class="app-shell-root min-h-screen bg-gray-50 dark:bg-dark-950">
    <!-- Background Decoration -->
    <div class="pointer-events-none fixed inset-0 bg-mesh-gradient"></div>

    <!-- Sidebar (also renders mobile drawer; in topnav mode renders top strip inside header area) -->
    <AppSidebar v-if="!isTopNav" />

    <!-- Main Content Area -->
    <div
      class="app-shell-main relative min-h-screen transition-all duration-300"
      :class="[
        isTopNav ? 'lg:ml-0' : sidebarCollapsed ? 'lg:ml-[72px]' : 'lg:ml-64'
      ]"
    >
      <div class="app-shell-canvas flex min-h-screen flex-col">
        <!-- Header -->
        <AppHeader />

        <!-- Horizontal Top Navigation (only rendered here in topnav mode; mobile still uses slide-out drawer) -->
        <AppSidebar v-if="isTopNav" top-nav-mode />

        <!-- Main Content -->
        <main class="app-shell-content flex-1 p-4 md:p-6 lg:p-8">
          <div class="app-main-inner">
            <slot />
          </div>
        </main>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import '@/styles/onboarding.css'
import { computed, onMounted } from 'vue'
import { useAppStore } from '@/stores'
import { useAuthStore } from '@/stores/auth'
import { useOnboardingTour } from '@/composables/useOnboardingTour'
import { useOnboardingStore } from '@/stores/onboarding'
import { activeUIThemePreset } from '@/utils/uiTheme'
import AppSidebar from './AppSidebar.vue'
import AppHeader from './AppHeader.vue'

const appStore = useAppStore()
const authStore = useAuthStore()
const sidebarCollapsed = computed(() => appStore.sidebarCollapsed)
const isAdmin = computed(() => authStore.user?.role === 'admin')
const isTopNav = computed(() => activeUIThemePreset.value.shell_layout === 'topnav')

const { replayTour } = useOnboardingTour({
  storageKey: isAdmin.value ? 'admin_guide' : 'user_guide',
  autoStart: true
})

const onboardingStore = useOnboardingStore()

onMounted(() => {
  onboardingStore.setReplayCallback(replayTour)
})

defineExpose({ replayTour })
</script>
