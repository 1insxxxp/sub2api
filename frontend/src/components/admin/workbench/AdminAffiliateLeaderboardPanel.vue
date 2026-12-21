<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { affiliatesAPI, type WorkbenchAffiliateLeaderboardItem as Leader } from '@/api/admin/affiliates'
import { PAvatar, PEmptyState, PErrorState, PRecordCard, PSkeleton, PTable } from '@/components/passion'
import { extractApiErrorMessage } from '@/utils/apiError'
import { formatCurrency, formatDateTime } from '@/utils/format'

const { t } = useI18n()
const leaders = ref<Leader[]>([])
const loading = ref(true)
const errorMessage = ref('')
const failedAvatars = ref(new Set<number>())

function avatar(leader: Leader) {
  const name = leader.inviter_username?.trim() || leader.inviter_email?.trim() || String(leader.inviter_id)
  return {
    name,
    fallback: Array.from(name)[0]?.toUpperCase() || '?',
    src: failedAvatars.value.has(leader.inviter_id) ? undefined : leader.inviter_avatar_url?.trim(),
  }
}

async function loadLeaderboard() {
  loading.value = true
  errorMessage.value = ''
  try {
    leaders.value = (await affiliatesAPI.getWorkbenchLeaderboard()).items || []
  } catch (error) {
    errorMessage.value = extractApiErrorMessage(error, t('common.tryAgain'))
  } finally {
    loading.value = false
  }
}

onMounted(loadLeaderboard)
</script>

<template>
  <section class="leaderboard" data-test="affiliate-leaderboard-panel" :aria-busy="loading">
    <header>
      <h2>{{ t('adminWorkbench.affiliateLeaderboard.title') }}</h2>
      <p class="secondary">{{ t('adminWorkbench.affiliateLeaderboard.subtitle') }}</p>
    </header>
    <div v-if="loading" role="status" data-test="affiliate-leaderboard-loading">
      <span class="p-visually-hidden">{{ t('common.loading') }}</span>
      <PSkeleton :lines="5" height="var(--p-size-table-row-default)" shape="rect" />
    </div>
    <PErrorState v-else-if="errorMessage" data-test="affiliate-leaderboard-error" role="alert"
      :title="t('adminWorkbench.affiliateLeaderboard.loadFailed')" :message="errorMessage"
      retryable :retry-label="t('common.retry')" @retry="loadLeaderboard" />
    <PEmptyState v-else-if="!leaders.length" data-test="affiliate-leaderboard-empty" illustration="empty"
      :title="t('adminWorkbench.affiliateLeaderboard.empty')" />
    <template v-else>
      <PTable class="leaderboard-table" :caption="t('adminWorkbench.affiliateLeaderboard.title')">
        <thead>
          <tr>
            <th scope="col">{{ t('adminWorkbench.affiliateLeaderboard.rank') }}</th>
            <th scope="col">{{ t('adminWorkbench.affiliateLeaderboard.user') }}</th>
            <th scope="col" data-align="end">{{ t('adminWorkbench.affiliateLeaderboard.invitedCount') }}</th>
            <th scope="col" data-align="end">{{ t('adminWorkbench.affiliateLeaderboard.qualifiedCount') }}</th>
            <th scope="col" data-align="end">{{ t('adminWorkbench.affiliateLeaderboard.totalRebate') }}</th>
            <th scope="col">{{ t('adminWorkbench.affiliateLeaderboard.lastInvitedAt') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="(leader, index) in leaders" :key="leader.inviter_id">
            <td class="rank">{{ index + 1 }}</td>
            <td>
              <div class="identity">
                <PAvatar v-bind="avatar(leader)" @error="failedAvatars.add(leader.inviter_id)" />
                <div>
                  <bdi>{{ leader.inviter_email || '-' }}</bdi>
                  <p class="secondary"><bdi>{{ leader.inviter_username || t('adminWorkbench.affiliateLeaderboard.noUsername') }}</bdi> · #{{ leader.inviter_id }}</p>
                </div>
              </div>
            </td>
            <td data-align="end"><strong>{{ leader.invited_count }}</strong></td>
            <td data-align="end">{{ leader.qualified_invitee_count }}</td>
            <td data-align="end">{{ formatCurrency(leader.total_rebate) }}</td>
            <td><time v-if="leader.last_invited_at" :datetime="leader.last_invited_at">{{ formatDateTime(leader.last_invited_at) }}</time><template v-else>-</template></td>
          </tr>
        </tbody>
      </PTable>
      <div class="leaderboard-cards">
        <PRecordCard v-for="(leader, index) in leaders" :key="leader.inviter_id">
          <template #identity>
            <div class="identity">
              <PAvatar v-bind="avatar(leader)" @error="failedAvatars.add(leader.inviter_id)" />
              <div>
                <bdi>{{ leader.inviter_email || '-' }}</bdi>
                <p class="secondary"><bdi>{{ leader.inviter_username || t('adminWorkbench.affiliateLeaderboard.noUsername') }}</bdi> · #{{ leader.inviter_id }}</p>
              </div>
            </div>
          </template>
          <template #status>
            <span class="rank"><span class="p-visually-hidden">{{ t('adminWorkbench.affiliateLeaderboard.rank') }}</span>#{{ index + 1 }}</span>
          </template>
          <template #summary>
            <dl><dt>{{ t('adminWorkbench.affiliateLeaderboard.invitedCount') }}</dt><dd>{{ leader.invited_count }}</dd></dl>
            <dl><dt>{{ t('adminWorkbench.affiliateLeaderboard.qualifiedCount') }}</dt><dd>{{ leader.qualified_invitee_count }}</dd></dl>
            <dl class="rebate"><dt>{{ t('adminWorkbench.affiliateLeaderboard.totalRebate') }}</dt><dd>{{ formatCurrency(leader.total_rebate) }}</dd></dl>
          </template>
          <template #details>
            <p class="secondary">{{ t('adminWorkbench.affiliateLeaderboard.lastInvitedAt') }}:
              <time v-if="leader.last_invited_at" :datetime="leader.last_invited_at">{{ formatDateTime(leader.last_invited_at) }}</time><template v-else>-</template>
            </p>
          </template>
        </PRecordCard>
      </div>
    </template>
  </section>
</template>

<style scoped>
.leaderboard { container: leaderboard / inline-size; display: grid; gap: var(--p-space-16); min-width: 0; }
.secondary, dt { font: var(--p-type-label); color: var(--p-color-text-secondary); }
.identity { display: flex; gap: var(--p-space-12); align-items: center; font-weight: 500; }
.identity > div { min-width: 0; overflow-wrap: anywhere; }
.rank { font-weight: 600; color: var(--p-color-text-secondary); white-space: nowrap; }
.leaderboard-table { display: none; }
.leaderboard-table td { padding-block: var(--p-space-8); }
.leaderboard-table :is(th, td):not(:nth-child(2)) { white-space: nowrap; width: 1%; }
.leaderboard-cards { display: grid; grid-template-columns: minmax(0, 1fr); gap: var(--p-space-12); }
.leaderboard-cards .p-record { background: var(--p-color-surface); align-content: start; }
.leaderboard-cards dd { font-weight: 600; }
.rebate { grid-column: 1 / -1; border-block-start: 1px solid var(--p-color-border-subtle); padding-block-start: var(--p-space-8); }
@container leaderboard (min-width: 640px) {
  .leaderboard-cards { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
@container leaderboard (min-width: 900px) {
  .leaderboard-table { display: block; }
  .leaderboard-cards { display: none; }
}
</style>
