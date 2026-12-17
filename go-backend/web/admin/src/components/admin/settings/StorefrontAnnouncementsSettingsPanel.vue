<template>
  <section class="w-full max-w-none space-y-5">
    <AdminStorefrontLanguageDisplayCard
      :model-value="locale"
      :language-options="languageOptions"
      :disabled="loading || saving"
      :loading="loading"
      aria-label="公告编辑语言"
      @update:model-value="emit('locale-change', $event)"
    />

    <div class="flex flex-wrap items-center justify-between gap-3">
      <p class="text-sm text-muted-foreground">当前语言有 {{ announcements.length }} 条公告。</p>
      <Button v-if="canEdit" type="button" variant="outline" :disabled="loading || saving" @click="addAnnouncement">
        <Plus class="size-4" />
        添加公告
      </Button>
    </div>

    <div v-if="announcements.length === 0" class="rounded-xl border border-dashed border-border p-8 text-center text-sm text-muted-foreground">
      当前语言还没有单独配置的公告。前台会显示已有的默认会员公告；点击“添加公告”可为当前语言新增文案。
    </div>

    <article
      v-for="(announcement, index) in announcements"
      :key="announcement.id"
      class="space-y-4 rounded-xl border border-border bg-card/60 p-4"
    >
      <div class="flex items-start justify-between gap-3">
        <div class="min-w-0">
          <span class="text-xs font-bold uppercase tracking-wider text-muted-foreground">公告 {{ index + 1 }}</span>
          <h3 class="mt-1 truncate text-sm font-black">{{ announcement.title || '未命名公告' }}</h3>
        </div>
        <div class="flex shrink-0 items-center gap-1">
          <Button type="button" variant="ghost" size="icon" :disabled="!canEdit || saving || index === 0" title="上移" @click="moveAnnouncement(index, -1)">
            <ArrowUp class="size-4" />
          </Button>
          <Button type="button" variant="ghost" size="icon" :disabled="!canEdit || saving || index === announcements.length - 1" title="下移" @click="moveAnnouncement(index, 1)">
            <ArrowDown class="size-4" />
          </Button>
          <Button type="button" variant="ghost" size="icon" :disabled="!canEdit || saving" title="删除公告" @click="removeAnnouncement(index)">
            <Trash2 class="size-4" />
          </Button>
        </div>
      </div>

      <div class="grid gap-4 md:grid-cols-2">
        <AdminFormField label="公告 ID" description="必须唯一且稳定，用来识别用户已读过的公告。">
          <Input v-model="announcement.id" :disabled="!canEdit || saving" class="font-mono" />
        </AdminFormField>
        <AdminFormField label="公告标题" required>
          <Input v-model="announcement.title" :disabled="!canEdit || saving" maxlength="160" />
        </AdminFormField>
        <AdminFormField label="公告内容" class="md:col-span-2">
          <Textarea v-model="announcement.description" :disabled="!canEdit || saving" class="min-h-28" maxlength="4000" />
        </AdminFormField>
        <AdminFormField label="跳转地址" description="可填写站内路径或 https:// 开头的网址。">
          <Input v-model="announcement.linkTo" :disabled="!canEdit || saving" placeholder="/resources/membershipandpoints" />
        </AdminFormField>
        <AdminFormField label="链接文字">
          <Input v-model="announcement.linkLabel" :disabled="!canEdit || saving" placeholder="查看详情" />
        </AdminFormField>
      </div>

      <div class="flex flex-wrap gap-x-6 gap-y-3 border-t border-dashed border-border pt-4">
        <label class="flex items-center gap-2 text-sm font-semibold">
          <input v-model="announcement.enabled" type="checkbox" :disabled="!canEdit || saving" class="size-4 accent-primary" />
          在前台显示
        </label>
        <label class="flex items-center gap-2 text-sm font-semibold">
          <input v-model="announcement.showRegistrationButton" type="checkbox" :disabled="!canEdit || saving" class="size-4 accent-primary" />
          显示“立即注册”按钮
        </label>
      </div>
    </article>

    <div class="flex justify-end border-t border-dashed border-border pt-5">
      <Button type="button" :disabled="!canEdit || saving || loading" @click="emit('save')">
        <LoaderCircle v-if="saving" class="size-4 animate-spin" />
        <Save v-else class="size-4" />
        {{ saving ? '保存中' : '保存公告' }}
      </Button>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { ArrowDown, ArrowUp, LoaderCircle, Plus, Save, Trash2 } from '@lucide/vue'
import AdminFormField from '@/components/admin/AdminFormField.vue'
import AdminStorefrontLanguageDisplayCard from '@/components/admin/AdminStorefrontLanguageDisplayCard.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { STOREFRONT_SUPPORTED_LANGUAGES, buildLanguageOptions } from '@/lib/languages'

export interface StorefrontAnnouncementSettingsCard {
  id: string
  title: string
  description: string
  linkTo: string
  linkLabel: string
  enabled: boolean
  showRegistrationButton: boolean
}

const props = withDefaults(defineProps<{
  announcements: StorefrontAnnouncementSettingsCard[]
  locale: string
  loading?: boolean
  saving?: boolean
  canEdit?: boolean
}>(), {
  loading: false,
  saving: false,
  canEdit: false,
})

const emit = defineEmits<{
  (event: 'locale-change', locale: string): void
  (event: 'save'): void
}>()

const languageOptions = computed(() => buildLanguageOptions(STOREFRONT_SUPPORTED_LANGUAGES))

const addAnnouncement = () => {
  const generatedAnnouncementId = typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function'
    ? `storefront-announcement-${crypto.randomUUID()}`
    : `storefront-announcement-${Date.now()}`
  props.announcements.push({
    id: generatedAnnouncementId,
    title: '',
    description: '',
    linkTo: '',
    linkLabel: '',
    enabled: true,
    showRegistrationButton: false,
  })
}

const removeAnnouncement = (index: number) => {
  props.announcements.splice(index, 1)
}

const moveAnnouncement = (index: number, offset: number) => {
  const destination = index + offset
  if (destination < 0 || destination >= props.announcements.length) return
  const [announcement] = props.announcements.splice(index, 1)
  props.announcements.splice(destination, 0, announcement)
}
</script>
