<template>
  <div>
    <el-cascader v-model="catid" clearable :props="props" :options="catTree" placeholder="请选择" @change="handleCatChange" />
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { getCatData } from '@/api/cat'
const props = ref({
  value: 'id',
  label: 'name',
})

const catid = ref(null)

const data = defineProps(['multi', 'catValue', 'checkStrictly'])
props.value.multiple = data.multi === undefined ? false : data.multi
props.value.checkStrictly = data.checkStrictly === undefined
catid.value = data.catValue !== undefined ? data.catValue : catid.value

const catTree = ref([])
const getCatTree = async() => {
  const r = await getCatData()
  if (r.code === 0) {
    catTree.value = r.data
  }
}
getCatTree()

const emit = defineEmits(['change'])

const handleCatChange = (value) => {
  emit('change', value)
}

</script>

<script>

export default {
  name: 'Cat',
  methods: {

  }
}
</script>
