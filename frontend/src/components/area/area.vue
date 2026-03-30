<template>
  <div>
    <el-cascader v-model="catid" clearable :props="props" :options="areaTree" placeholder="请选择" @change="handleCatChange" />
  </div>
</template>

<script setup>
import { ref, reactive } from 'vue'
import { getAll } from '@/api/area'
const props = reactive({
  checkStrictly: true,
  value: 'areaid',
  label: 'name',
  multiple: false
})

const propsData = defineProps(['settings'])
if (propsData.settings !== undefined && 'multiple' in propsData.settings) {
  props.multiple = propsData.settings.multiple
}

const catid = ref(0)
const areaTree = ref([])
const getAllArea = async() => {
  const r = await getAll()
  if (r.code === 0) {
    areaTree.value = r.data
    if (propsData.settings !== undefined && propsData.settings.level === 2) {
      areaTree.value.forEach((item) => {
        item.children.forEach(c => {
          c.children = []
        })
      })
    }
  }
}
getAllArea()

const emit = defineEmits(['change'])

const handleCatChange = (value) => {
  emit('change', value)
}

</script>

<script>

export default {
  name: 'Area',
  methods: {

  }
}
</script>

<style>
.el-cascader-menu__wrap.el-scrollbar__wrap {
    height: 350px;
}
</style>
