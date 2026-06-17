<script setup lang="ts">
import { computed } from "vue";

import { getExportarValidasUrl, type Importacao } from "../services/api";

const props = defineProps<{
  imports: Importacao[];
  loading: boolean;
  selectedId: string | null;
}>();

const emit = defineEmits<{
  openErrors: [id: string];
}>();

const formatter = new Intl.DateTimeFormat("pt-BR", {
  dateStyle: "short",
  timeStyle: "medium"
});

const hasImports = computed(() => props.imports.length > 0);

function statusLabel(status: Importacao["status"]): string {
  switch (status) {
    case "processando":
      return "Processando";
    case "concluido":
      return "Concluida";
    case "erro":
      return "Falhou";
    default:
      return "Pendente";
  }
}

function statusHint(item: Importacao): string {
  switch (item.status) {
    case "processando":
      return `${item.processadas} de ${item.total || "?"} linhas validadas ate agora.`;
    case "concluido":
      return item.invalidas > 0 ? "A importacao concluiu com linhas invalidas para revisao." : "Importacao encerrada sem linhas invalidas.";
    case "erro":
      return item.mensagem || "A importacao foi interrompida por um erro estrutural.";
    default:
      return "Aguardando inicio do processamento.";
  }
}

function ctaLabel(item: Importacao): string {
  if (item.status === "processando") {
    return item.invalidas > 0 ? "Acompanhar erros" : "Acompanhar importacao";
  }

  if (item.invalidas > 0) {
    return "Ver linhas invalidas";
  }

  if (item.status === "erro") {
    return "Ver detalhes";
  }

  return "Sem erros";
}

function canOpenDetails(item: Importacao): boolean {
  return item.status === "processando" || item.invalidas > 0 || item.status === "erro";
}

function canExportValidRows(item: Importacao): boolean {
  return item.status === "concluido" && item.validas > 0;
}

function formatDate(value: string | undefined): string {
  if (!value) {
    return "em andamento";
  }

  return formatter.format(new Date(value));
}

function formatDuration(item: Importacao): string {
  if (!item.fim_em) {
    return "em andamento";
  }

  const inicio = new Date(item.inicio_em).getTime();
  const fim = new Date(item.fim_em).getTime();
  const diffMs = Math.max(0, fim - inicio);
  const diffSec = diffMs / 1000;

  if (diffSec < 1) {
    return `${diffMs.toFixed(0)} ms`;
  }

  if (diffSec < 60) {
    return `${diffSec.toFixed(diffSec >= 10 ? 0 : 1)} s`;
  }

  const minutos = Math.floor(diffSec / 60);
  const segundos = Math.round(diffSec % 60);
  return `${minutos} min ${segundos}s`;
}

function progressLabel(item: Importacao): string {
  return `${item.percentual.toFixed(0)}%`;
}

function exportUrl(item: Importacao): string {
  return getExportarValidasUrl(item.id);
}
</script>

<template>
  <section class="monitor-panel">
    <div class="section-header">
      <div>
        <p class="eyebrow">Monitoramento</p>
        <h2>Lotes e progresso operacional</h2>
      </div>
      <span class="section-badge">
        {{ loading && !hasImports ? "Carregando painel..." : `${imports.length} lote(s) acompanhados` }}
      </span>
    </div>

    <div v-if="!hasImports" class="empty-state">
      <strong>O painel ainda esta vazio.</strong>
      <span>Assim que um CSV for enviado, os cards aparecem aqui com progresso, duracao e detalhamento dos erros.</span>
    </div>

    <div v-else class="imports-grid">
      <article
        v-for="item in imports"
        :key="item.id"
        class="import-card"
        :data-status="item.status"
        :data-selected="selectedId === item.id"
      >
        <div class="card-top">
          <div class="card-title-group">
            <div class="title-row">
              <h3>{{ item.arquivo }}</h3>
              <span class="status-pill" :data-status="item.status">
                {{ statusLabel(item.status) }}
              </span>
            </div>
            <p class="card-hint">{{ statusHint(item) }}</p>
          </div>
        </div>

        <div class="progress-shell">
          <div class="progress-track">
            <div class="progress-fill" :style="{ width: `${item.percentual.toFixed(2)}%` }"></div>
          </div>
          <div class="progress-meta">
            <strong>{{ progressLabel(item) }}</strong>
            <span>{{ item.processadas }} / {{ item.total || "?" }} linhas</span>
          </div>
        </div>

        <div class="stats-grid">
          <article>
            <span>Inicio</span>
            <strong>{{ formatDate(item.inicio_em) }}</strong>
          </article>
          <article>
            <span>Duracao</span>
            <strong>{{ formatDuration(item) }}</strong>
          </article>
          <article>
            <span>Validas</span>
            <strong>{{ item.validas }}</strong>
          </article>
          <article>
            <span>Invalidas</span>
            <strong>{{ item.invalidas }}</strong>
          </article>
        </div>

        <p v-if="item.mensagem" class="error-message">{{ item.mensagem }}</p>

        <div class="card-footer">
          <span class="footer-note">
            {{ item.status === "concluido" ? "Fim em " + formatDate(item.fim_em) : "Atualizando pelo polling do painel" }}
          </span>

          <div class="card-actions">
            <a
              v-if="canExportValidRows(item)"
              class="export-link"
              :href="exportUrl(item)"
            >
              Exportar linhas validas como JSON
            </a>

            <button class="ghost-button" :disabled="!canOpenDetails(item)" @click="emit('openErrors', item.id)">
              {{ ctaLabel(item) }}
            </button>
          </div>
        </div>
      </article>
    </div>
  </section>
</template>

<style scoped>
.monitor-panel {
  display: grid;
  gap: 1.5rem;
  padding: 1.6rem;
  border: 1px solid rgba(31, 57, 112, 0.12);
  border-radius: 32px;
  background: rgba(255, 252, 247, 0.8);
  backdrop-filter: blur(18px);
  box-shadow: 0 26px 70px rgba(14, 24, 44, 0.08);
}

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 1rem;
}

.section-header h2 {
  margin: 0.35rem 0 0;
  font-family: "Iowan Old Style", "Palatino Linotype", "Book Antiqua", serif;
  font-size: clamp(1.55rem, 2vw, 2.1rem);
}

.eyebrow {
  margin: 0;
  color: #9b5c16;
  text-transform: uppercase;
  letter-spacing: 0.12em;
  font-size: 0.78rem;
  font-weight: 800;
}

.section-badge {
  padding: 0.55rem 0.9rem;
  border-radius: 999px;
  background: rgba(24, 49, 113, 0.08);
  color: #183171;
  font-weight: 700;
}

.empty-state {
  display: grid;
  gap: 0.45rem;
  padding: 2rem;
  border-radius: 24px;
  background:
    linear-gradient(135deg, rgba(203, 146, 77, 0.08), rgba(255, 252, 247, 0.6)),
    radial-gradient(circle at top right, rgba(12, 157, 135, 0.16), transparent 45%);
  color: #33415d;
}

.empty-state strong {
  font-size: 1.05rem;
}

.imports-grid {
  display: grid;
  gap: 1rem;
}

.import-card {
  display: grid;
  gap: 1rem;
  padding: 1.3rem;
  border-radius: 28px;
  border: 1px solid rgba(24, 49, 113, 0.12);
  background:
    linear-gradient(180deg, rgba(255, 255, 255, 0.96), rgba(246, 249, 255, 0.9)),
    radial-gradient(circle at top right, rgba(203, 146, 77, 0.08), transparent 48%);
  transition: transform 0.22s ease, box-shadow 0.22s ease, border-color 0.22s ease;
}

.import-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 16px 40px rgba(14, 24, 44, 0.08);
}

.import-card[data-selected="true"] {
  border-color: rgba(12, 157, 135, 0.4);
  box-shadow: 0 0 0 1px rgba(12, 157, 135, 0.14), 0 20px 44px rgba(12, 157, 135, 0.12);
}

.import-card[data-status="erro"] {
  background:
    linear-gradient(180deg, rgba(255, 251, 251, 0.97), rgba(255, 245, 245, 0.92)),
    radial-gradient(circle at top right, rgba(193, 70, 70, 0.12), transparent 45%);
}

.card-top,
.card-title-group,
.progress-shell {
  display: grid;
  gap: 0.65rem;
}

.title-row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 1rem;
}

.title-row h3 {
  margin: 0;
  font-size: 1.18rem;
}

.card-hint {
  margin: 0;
  color: #5b677f;
  line-height: 1.5;
}

.status-pill {
  padding: 0.42rem 0.78rem;
  border-radius: 999px;
  font-size: 0.78rem;
  font-weight: 800;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  white-space: nowrap;
}

.status-pill[data-status="processando"] {
  background: rgba(203, 146, 77, 0.16);
  color: #9b5c16;
}

.status-pill[data-status="concluido"] {
  background: rgba(12, 157, 135, 0.14);
  color: #0b7464;
}

.status-pill[data-status="erro"] {
  background: rgba(193, 70, 70, 0.14);
  color: #9b2f2f;
}

.progress-track {
  height: 14px;
  overflow: hidden;
  border-radius: 999px;
  background: rgba(24, 49, 113, 0.1);
}

.progress-fill {
  height: 100%;
  border-radius: 999px;
  background: linear-gradient(90deg, #cb924d 0%, #0c9d87 52%, #183171 100%);
  transition: width 0.35s ease;
}

.progress-meta {
  display: flex;
  justify-content: space-between;
  gap: 1rem;
  align-items: baseline;
  color: #41506b;
}

.progress-meta strong {
  font-size: 1.05rem;
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 0.8rem;
}

.stats-grid article {
  display: grid;
  gap: 0.3rem;
  padding: 0.9rem;
  border-radius: 18px;
  background: rgba(255, 255, 255, 0.8);
  border: 1px solid rgba(24, 49, 113, 0.08);
}

.stats-grid span {
  color: #67758d;
  font-size: 0.8rem;
  text-transform: uppercase;
  letter-spacing: 0.08em;
}

.stats-grid strong {
  color: #17243f;
  font-size: 1rem;
}

.error-message {
  margin: 0;
  padding: 0.95rem 1rem;
  border-radius: 16px;
  background: rgba(193, 70, 70, 0.08);
  color: #982f2f;
  font-weight: 600;
}

.card-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
}

.card-actions {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  flex-wrap: wrap;
  justify-content: flex-end;
}

.footer-note {
  color: #5f6e88;
  font-size: 0.92rem;
}

.export-link {
  padding: 0.8rem 1rem;
  border-radius: 14px;
  border: 1px solid rgba(24, 49, 113, 0.14);
  background: rgba(24, 49, 113, 0.05);
  color: #183171;
  font-weight: 700;
  text-decoration: none;
  transition: transform 0.2s ease, background 0.2s ease, border-color 0.2s ease;
}

.export-link:hover {
  transform: translateY(-1px);
  background: rgba(24, 49, 113, 0.1);
  border-color: rgba(24, 49, 113, 0.22);
}

.ghost-button {
  padding: 0.82rem 1rem;
  border: none;
  border-radius: 14px;
  background: #183171;
  color: white;
  font-weight: 700;
  cursor: pointer;
  transition: transform 0.2s ease, opacity 0.2s ease, background 0.2s ease;
}

.ghost-button:hover:not(:disabled) {
  transform: translateY(-1px);
  background: #12285f;
}

.ghost-button:disabled {
  opacity: 0.4;
  cursor: not-allowed;
}

@media (max-width: 860px) {
  .title-row,
  .card-footer,
  .progress-meta,
  .section-header {
    flex-direction: column;
    align-items: flex-start;
  }

  .stats-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 540px) {
  .monitor-panel {
    padding: 1.2rem;
  }

  .stats-grid {
    grid-template-columns: 1fr;
  }
}
</style>
