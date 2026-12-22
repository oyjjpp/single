import { onMounted, ref } from 'vue'
import { fetchDictOptions, type DictOptionItem } from '@/api/system'

export function useDict(type: string) {
  const options = ref<DictOptionItem[]>([])

  async function load() {
    options.value = await fetchDictOptions(type)
  }

  function label(value: string | number | undefined, fallback = '-') {
    const matched = options.value.find((item) => item.value === String(value ?? ''))
    return matched?.label || fallback
  }

  onMounted(() => {
    void load()
  })

  return { options, load, label }
}

export function useStatusDict() {
  const dict = useDict('sys_normal_disable')
  function statusLabel(value: number | undefined) {
    return dict.label(value, value === 1 ? '启用' : '停用')
  }
  return { ...dict, statusLabel }
}
