<script setup lang="ts">
import { computed } from "vue";

import type { LinhaErro } from "../services/api";

interface Summary {
  total: number;
  validas: number;
  invalidas: number;
  processadas: number;
  percentual: number;
  status: "pendente" | "processando" | "concluido" | "erro";
}

const props = defineProps<{
  visible: boolean;
  loading: boolean;
  title: string;
  errors: LinhaErro[];
  totalErrors: number;
  page: number;
  limit: number;
  summary: Summary | null;
}>();

const emit = defineEmits<{
  close: [];
  changePage: [page: number];
}>();

const totalPages = computed(() => Math.max(1, Math.ceil(props.totalErrors / Math.max(1, props.limit))));
const rangeStart = computed(() => {
  if (props.totalErrors === 0 || props.errors.length === 0) {
    return 0;
  }

  return (props.page - 1) * props.limit + 1;
});
const rangeEnd = computed(() => {
  if (props.totalErrors === 0 || props.errors.length === 0) {
    return 0;
  }

  return rangeStart.value + props.errors.length - 1;
});

const stateDescription = computed(() => {
  if (!props.summary) {
    return "Nenhuma importacao selecionada.";
  }

  if (props.loading) {
    return "Buscando a pagina atual de erros da importacao selecionada.";
  }

  if (props.errors.length > 0) {
    return `Exibindo ${rangeStart.value}-${rangeEnd.value} de ${props.totalErrors} linha(s) invalida(s).`;
  }

  if (props.summary.status === "processando") {
    return "Ainda nao existem erros registrados nesta importacao. O backend segue validando novas linhas.";
  }

  return "A importacao nao retornou linhas invalidas.";
});

function closeDrawer() {
  emit("close");
}

function changePage(nextPage: number) {
  if (nextPage < 1 || nextPage > totalPages.value || nextPage === props.page) {
    return;
  }

  emit("changePage", nextPage);
}

function cellHasError(error: LinhaErro, field: string): boolean {
  const motivo = error.motivo.toLowerCase();

  if (motivo.includes("linha duplicada")) {
    return ["origem", "destino", "peso_min", "peso_max"].includes(field);
  }

  if (motivo.includes("peso_max deve ser maior que peso_min")) {
    return field === "peso_min" || field === "peso_max";
  }

  if (motivo.includes("peso_min")) {
    return field === "peso_min";
  }

  if (motivo.includes("peso_max")) {
    return field === "peso_max";
  }

  if (motivo.includes("valor")) {
    return field === "valor";
  }

  if (motivo.includes("campo origem")) {
    return field === "origem";
  }

  if (motivo.includes("campo destino")) {
    return field === "destino";
  }

  return false;
}
</script>

<template>
  <transition name="fade">
    <div v-if="visible" class="drawer-shell" @click.self="closeDrawer">
      <aside class="drawer">
        <header class="drawer-header">
          <div>
            <p class="eyebrow">Linhas invalidas</p>
            <h2>{{ title }}</h2>
            <p class="drawer-description">{{ stateDescription }}</p>
          </div>
          <button class="close-button" @click="closeDrawer">Fechar</button>
        </header>

        <section v-if="summary" class="summary-strip">
          <article>
            <span>Status</span>
            <strong>{{ summary.status }}</strong>
          </article>
          <article>
            <span>Total</span>
            <strong>{{ summary.total }}</strong>
          </article>
          <article>
            <span>Processadas</span>
            <strong>{{ summary.processadas }}</strong>
          </article>
          <article>
            <span>Invalidas</span>
            <strong>{{ summary.invalidas }}</strong>
          </article>
          <article>
            <span>Progresso</span>
            <strong>{{ summary.percentual.toFixed(0) }}%</strong>
          </article>
        </section>

        <div class="legend-row">
          <span class="legend-chip">Celulas coloridas indicam o campo diretamente relacionado ao motivo do erro.</span>
        </div>

        <div v-if="loading" class="drawer-state">
          <strong>Carregando detalhes...</strong>
          <span>O painel esta pedindo a proxima pagina ao backend.</span>
        </div>

        <div v-else-if="errors.length === 0" class="drawer-state">
          <strong>Nada para listar nesta pagina.</strong>
          <span>{{ stateDescription }}</span>
        </div>

        <template v-else>
          <div class="table-wrapper">
            <table>
              <thead>
                <tr>
                  <th>Linha</th>
                  <th>Origem</th>
                  <th>Destino</th>
                  <th>Peso min.</th>
                  <th>Peso max.</th>
                  <th>Valor</th>
                  <th>Motivo</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="(error, index) in errors" :key="`${error.linha}-${error.motivo}-${index}`">
                  <td>{{ error.linha }}</td>
                  <td :class="{ 'cell-error': cellHasError(error, 'origem') }">{{ error.dados.origem || "—" }}</td>
                  <td :class="{ 'cell-error': cellHasError(error, 'destino') }">{{ error.dados.destino || "—" }}</td>
                  <td :class="{ 'cell-error': cellHasError(error, 'peso_min') }">{{ error.dados.peso_min || "—" }}</td>
                  <td :class="{ 'cell-error': cellHasError(error, 'peso_max') }">{{ error.dados.peso_max || "—" }}</td>
                  <td :class="{ 'cell-error': cellHasError(error, 'valor') }">{{ error.dados.valor || "—" }}</td>
                  <td class="reason">{{ error.motivo }}</td>
                </tr>
              </tbody>
            </table>
          </div>

          <footer class="drawer-footer">
            <span>Pagina {{ page }} de {{ totalPages }}</span>
            <span class="range-label">{{ rangeStart }}-{{ rangeEnd }} de {{ totalErrors }}</span>
            <div class="pagination">
              <button :disabled="page === 1" @click="changePage(page - 1)">Anterior</button>
              <button :disabled="page === totalPages" @click="changePage(page + 1)">Proxima</button>
            </div>
          </footer>
        </template>
      </aside>
    </div>
  </transition>
</template>

<style scoped>
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.25s ease;
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}

.drawer-shell {
  position: fixed;
  inset: 0;
  display: flex;
  justify-content: flex-end;
  padding: 1rem;
  background: rgba(8, 16, 34, 0.48);
  backdrop-filter: blur(10px);
  z-index: 30;
}

.drawer {
  width: min(980px, 100%);
  height: 100%;
  display: grid;
  grid-template-rows: auto auto auto 1fr auto;
  gap: 1rem;
  padding: 1.5rem;
  border-radius: 32px;
  background:
    linear-gradient(180deg, rgba(255, 252, 247, 0.98), rgba(248, 251, 255, 0.95)),
    radial-gradient(circle at top right, rgba(203, 146, 77, 0.12), transparent 36%);
  box-shadow: 0 28px 80px rgba(10, 18, 40, 0.22);
}

.drawer-header {
  display: flex;
  justify-content: space-between;
  gap: 1rem;
  align-items: flex-start;
}

.drawer-header h2 {
  margin: 0.35rem 0 0;
  font-family: "Iowan Old Style", "Palatino Linotype", "Book Antiqua", serif;
  font-size: clamp(1.55rem, 2vw, 2rem);
}

.drawer-description {
  margin: 0.55rem 0 0;
  color: #5f6d87;
  max-width: 70ch;
}

.eyebrow {
  margin: 0;
  color: #9b5c16;
  font-size: 0.78rem;
  letter-spacing: 0.12em;
  text-transform: uppercase;
  font-weight: 800;
}

.close-button {
  padding: 0.82rem 1rem;
  border: none;
  border-radius: 14px;
  background: #183171;
  color: white;
  font-weight: 700;
  cursor: pointer;
}

.summary-strip {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: 0.75rem;
}

.summary-strip article,
.legend-row {
  border-radius: 18px;
  border: 1px solid rgba(24, 49, 113, 0.1);
  background: rgba(255, 255, 255, 0.86);
}

.summary-strip article {
  display: grid;
  gap: 0.25rem;
  padding: 0.9rem 1rem;
}

.summary-strip span {
  font-size: 0.78rem;
  color: #697892;
  text-transform: uppercase;
  letter-spacing: 0.08em;
}

.summary-strip strong {
  color: #17243f;
  font-size: 1.02rem;
}

.legend-row {
  padding: 0.9rem 1rem;
}

.legend-chip {
  display: inline-flex;
  padding: 0.35rem 0.7rem;
  border-radius: 999px;
  background: rgba(12, 157, 135, 0.1);
  color: #0b7464;
  font-size: 0.9rem;
  font-weight: 600;
}

.drawer-state {
  display: grid;
  place-content: center;
  gap: 0.4rem;
  text-align: center;
  color: #4d5a72;
}

.table-wrapper {
  overflow: auto;
  border-radius: 22px;
  background: rgba(255, 255, 255, 0.92);
  border: 1px solid rgba(24, 49, 113, 0.12);
}

table {
  width: 100%;
  min-width: 780px;
  border-collapse: collapse;
}

th,
td {
  padding: 0.95rem 1rem;
  text-align: left;
  border-bottom: 1px solid rgba(23, 36, 63, 0.08);
}

thead th {
  position: sticky;
  top: 0;
  background: #f2f6ff;
  color: #21315a;
  font-size: 0.8rem;
  text-transform: uppercase;
  letter-spacing: 0.08em;
}

tbody tr:nth-child(even) {
  background: rgba(244, 248, 255, 0.7);
}

.cell-error {
  background: rgba(193, 70, 70, 0.12);
  color: #912121;
  font-weight: 700;
}

.reason {
  min-width: 260px;
  color: #982f2f;
  font-weight: 600;
}

.drawer-footer {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 1rem;
  color: #475572;
}

.range-label {
  color: #67758d;
  font-size: 0.92rem;
}

.pagination {
  display: flex;
  gap: 0.75rem;
}

.pagination button {
  padding: 0.8rem 1rem;
  border: none;
  border-radius: 12px;
  background: rgba(24, 49, 113, 0.1);
  color: #183171;
  font-weight: 700;
  cursor: pointer;
}

.pagination button:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}

@media (max-width: 860px) {
  .summary-strip {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .drawer-header,
  .drawer-footer {
    flex-direction: column;
    align-items: flex-start;
  }
}

@media (max-width: 720px) {
  .drawer-shell {
    padding: 0;
  }

  .drawer {
    border-radius: 0;
    padding: 1rem;
  }
}
</style>
