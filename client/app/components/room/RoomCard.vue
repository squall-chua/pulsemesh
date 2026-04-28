<template>
  <div class="card flex items-center justify-between">
    <div>
      <h3 class="text-lg font-semibold">{{ name || room.id.split('-')[0] }}</h3>
      <p class="text-sm text-secondary">{{ room.peer_count }} participant{{ room.peer_count !== 1 ? 's' : '' }} active</p>
    </div>
    
    <button @click="handleJoin" class="btn btn-primary">
      Join Room
    </button>
  </div>
</template>

<script setup lang="ts">
const props = defineProps<{
  room: { id: string; peer_count: number }
  name?: string
}>()

const router = useRouter()

const handleJoin = () => {
  console.log(`Joining room: ${props.room.id}`)
  router.push(`/room/${props.room.id}`)
}
</script>
