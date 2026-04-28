<template>
  <div class="app-container">
    <NuxtLayout>
      <NuxtPage />
    </NuxtLayout>
  </div>
</template>

<script setup lang="ts">
const { init } = useAuth()

onMounted(() => {
  init()
})
</script>

<style>
.app-container {
  min-h-screen: 100vh;
}
</style>
