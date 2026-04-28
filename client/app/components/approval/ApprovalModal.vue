<template>
  <div v-if="pendingRequests.length > 0" class="modal-overlay">
    <div class="card w-full max-w-sm p-xl animate-in">
      <h3 class="text-xl mb-md">Join Request</h3>
      <p class="text-secondary mb-xl">
        <strong class="text-text-primary">{{ pendingRequests[0].username }}</strong> wants to join this workspace.
      </p>
      
      <div class="flex gap-md">
        <button @click="$emit('reject', pendingRequests[0].from)" class="btn flex-1 bg-bg-tertiary hover:bg-danger/20 hover:text-danger">
          Deny
        </button>
        <button @click="$emit('approve', pendingRequests[0])" class="btn btn-primary flex-1">
          Approve
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
defineProps<{
  pendingRequests: { from: string; username: string }[]
}>()

defineEmits(['approve', 'reject'])
</script>

<style scoped>
.modal-overlay {
  position: fixed;
  inset: 0;
  background-color: rgba(0, 0, 0, 0.7);
  backdrop-filter: blur(8px);
  z-index: 100;
  display: flex;
  items-center: center;
  justify-content: center;
}
.animate-in {
  animation: slide-up 0.3s cubic-bezier(0.4, 0, 0.2, 1);
}
@keyframes slide-up {
  from { opacity: 0; transform: translateY(20px); }
  to { opacity: 1; transform: translateY(0); }
}
</style>
