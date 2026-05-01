<template>
  <div v-if="pendingRequests.length > 0" class="modal-overlay">
    <div class="glass-card modal-content animate-pop">
      <div class="modal-icon">
        <svg xmlns="http://www.w3.org/2000/svg" width="32" height="32" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M16 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><polyline points="16 11 18 13 22 9"/></svg>
      </div>
      
      <h3 class="modal-title">Access Request</h3>
      <p class="modal-desc">
        <span class="user-highlight">{{ pendingRequests[0].username }}</span> is knocking on this workspace's door.
      </p>
      
      <div class="modal-actions">
        <button @click="$emit('reject', pendingRequests[0].from)" class="btn-deny">
          Deny Entry
        </button>
        <button @click="$emit('approve', pendingRequests[0])" class="btn-primary flex-1">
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
  background-color: rgba(2, 6, 23, 0.85);
  backdrop-filter: blur(12px);
  z-index: 200;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 1.5rem;
}

.modal-content {
  width: 100%;
  max-width: 400px;
  padding: 2.5rem;
  text-align: center;
  background: var(--bg-card);
}

.modal-icon {
  width: 64px;
  height: 64px;
  background: var(--brand-glow);
  color: var(--brand-primary);
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  margin: 0 auto 1.5rem;
}

.modal-title {
  font-size: 1.5rem;
  font-weight: 700;
  margin-bottom: 0.75rem;
}

.modal-desc {
  color: var(--text-dim);
  line-height: 1.6;
  margin-bottom: 2rem;
}

.user-highlight {
  color: var(--text-main);
  font-weight: 700;
}

.modal-actions {
  display: flex;
  gap: 1rem;
}

.btn-deny {
  flex: 1;
  background: var(--bg-surface);
  color: var(--text-muted);
  border: 1px solid var(--bg-elevated);
  padding: 0.75rem;
  border-radius: var(--ui-radius);
  font-weight: 600;
  cursor: pointer;
  transition: all 0.2s;
}

.btn-deny:hover {
  background: rgba(239, 68, 68, 0.1);
  color: var(--danger);
  border-color: var(--danger);
}

.animate-pop {
  animation: pop 0.4s cubic-bezier(0.34, 1.56, 0.64, 1);
}

@keyframes pop {
  0% { opacity: 0; transform: scale(0.9) translateY(10px); }
  100% { opacity: 1; transform: scale(1) translateY(0); }
}
</style>
