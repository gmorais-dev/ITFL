<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from "vue";

import ErrorDrawer from "./components/ErrorDrawer.vue";
import ImportList from "./components/ImportList.vue";
import {
  buscarErros,
  listarImportacoes,
  uploadCsv,
  type ErrosResponse,
  type Importacao
} from "./services/api";

const ERROR_PAGE_SIZE = 8;

const importacoes = ref<Importacao[]>([]);
const carregandoImportacoes = ref(false);
const enviandoArquivos = ref(false);
const drawerAberto = ref(false);
const drawerCarregando = ref(false);
const importacaoSelecionadaId = ref<string | null>(null);
const errosSelecionados = ref<ErrosResponse | null>(null);
const paginaErrosAtual = ref(1);
const nomesArquivos = ref<string[]>([]);
const mensagemSucesso = ref<string | null>(null);
const mensagemErro = ref<string | null>(null);
const inputArquivos = ref<HTMLInputElement | null>(null);
const ultimaAtualizacaoEm = ref<Date | null>(null);
const falhasPollingConsecutivas = ref(0);
const abaOculta = ref(typeof document !== "undefined" ? document.hidden : false);
const pollingDelayAtual = ref(0);
const pollingEmAndamento = ref(false);

let pollingTimeoutId: number | null = null;
let tokenRespostaErros = 0;

const formatterHorario = new Intl.DateTimeFormat("pt-BR", {
  hour: "2-digit",
  minute: "2-digit",
  second: "2-digit"
});

const resumoGeral = computed(() =>
  importacoes.value.reduce(
    (acc, item) => {
      acc.total += item.total;
      acc.validas += item.validas;
      acc.invalidas += item.invalidas;
      acc.processadas += item.processadas;
      return acc;
    },
    { total: 0, validas: 0, invalidas: 0, processadas: 0 }
  )
);

const importacoesProcessando = computed(
  () => importacoes.value.filter((item) => item.status === "processando").length
);

const importacoesConcluidas = computed(
  () => importacoes.value.filter((item) => item.status === "concluido").length
);

const importacaoSelecionada = computed(() =>
  importacoes.value.find((item) => item.id === importacaoSelecionadaId.value) ?? null
);

const resumoDetalhe = computed(() => {
  const item = importacaoSelecionada.value;
  if (!item) {
    return null;
  }

  return {
    total: item.total,
    validas: item.validas,
    invalidas: item.invalidas,
    processadas: item.processadas,
    percentual: item.percentual,
    status: item.status
  };
});

const tituloDetalhe = computed(() => {
  const item = importacaoSelecionada.value;
  if (!item) {
    return "Detalhes da importacao";
  }

  return `${item.arquivo} · ${item.invalidas} linha(s) invalida(s)`;
});

const totalErrosSelecionados = computed(() => errosSelecionados.value?.total ?? 0);
const errosDaPaginaAtual = computed(() => errosSelecionados.value?.erros ?? []);

const cadenciaPollingLabel = computed(() => {
  if (pollingDelayAtual.value <= 0) {
    return "aguardando";
  }

  if (pollingDelayAtual.value < 1000) {
    return `${pollingDelayAtual.value} ms`;
  }

  return `${(pollingDelayAtual.value / 1000).toFixed(pollingDelayAtual.value % 1000 === 0 ? 0 : 1)} s`;
});

const statusSincronizacao = computed(() => {
  if (falhasPollingConsecutivas.value > 0) {
    return "instavel";
  }

  if (importacoesProcessando.value > 0) {
    return "monitorando";
  }

  return "ok";
});

const statusSincronizacaoLabel = computed(() => {
  switch (statusSincronizacao.value) {
    case "instavel":
      return "Conexao instavel";
    case "monitorando":
      return "Atualizacao em tempo real";
    default:
      return "Painel sincronizado";
  }
});

const ultimaAtualizacaoLabel = computed(() => {
  if (!ultimaAtualizacaoEm.value) {
    return "Aguardando leitura inicial";
  }

  return formatterHorario.format(ultimaAtualizacaoEm.value);
});

const descricaoPolling = computed(() => {
  if (abaOculta.value) {
    return "A aba esta em segundo plano, entao o painel reduz a frequencia para economizar rede.";
  }

  if (falhasPollingConsecutivas.value > 0) {
    return "Falhas no polling ativam backoff progressivo para evitar tempestade de requisicoes.";
  }

  if (importacoesProcessando.value > 0) {
    return "Com importacoes ativas, o polling acelera para refletir o progresso quase em tempo real.";
  }

  return "Sem importacoes em andamento, o painel desacelera e evita chamadas desnecessarias.";
});

const faixaErrosAtual = computed(() => {
  if (!errosSelecionados.value || errosSelecionados.value.erros.length === 0) {
    return "Nenhuma linha nesta pagina";
  }

  const inicio = (errosSelecionados.value.page - 1) * errosSelecionados.value.limit + 1;
  const fim = inicio + errosSelecionados.value.erros.length - 1;
  return `${inicio}-${fim} de ${errosSelecionados.value.total}`;
});

async function carregarImportacoes(options: { silent?: boolean } = {}) {
  const { silent = false } = options;
  if (!silent) {
    carregandoImportacoes.value = true;
  }

  try {
    importacoes.value = await listarImportacoes();
    ultimaAtualizacaoEm.value = new Date();
  } finally {
    if (!silent) {
      carregandoImportacoes.value = false;
    }
  }
}

async function carregarErrosSelecionados(options: { silent?: boolean } = {}) {
  if (!importacaoSelecionadaId.value) {
    errosSelecionados.value = null;
    return;
  }

  const { silent = false } = options;
  const tokenAtual = ++tokenRespostaErros;

  if (!silent) {
    drawerCarregando.value = true;
  }

  try {
    const response = await buscarErros(importacaoSelecionadaId.value, {
      page: paginaErrosAtual.value,
      limit: ERROR_PAGE_SIZE
    });

    if (tokenAtual !== tokenRespostaErros) {
      return;
    }

    errosSelecionados.value = response;
  } finally {
    if (!silent && tokenAtual === tokenRespostaErros) {
      drawerCarregando.value = false;
    }
  }
}

async function abrirErros(id: string) {
  if (importacaoSelecionadaId.value !== id) {
    paginaErrosAtual.value = 1;
  }

  importacaoSelecionadaId.value = id;
  drawerAberto.value = true;
  mensagemErro.value = null;

  try {
    await carregarErrosSelecionados();
  } catch (error) {
    errosSelecionados.value = null;
    mensagemErro.value = normalizarMensagemErro(error, "Falha ao buscar os erros da importacao.");
  }
}

function fecharDrawer() {
  drawerAberto.value = false;
  importacaoSelecionadaId.value = null;
  errosSelecionados.value = null;
  paginaErrosAtual.value = 1;
}

async function mudarPaginaErros(page: number) {
  if (!drawerAberto.value || !importacaoSelecionadaId.value || page === paginaErrosAtual.value || page <= 0) {
    return;
  }

  paginaErrosAtual.value = page;

  try {
    await carregarErrosSelecionados();
  } catch (error) {
    mensagemErro.value = normalizarMensagemErro(error, "Falha ao paginar os erros da importacao.");
  }
}

function atualizarArquivosSelecionados(event: Event) {
  const target = event.target as HTMLInputElement;
  nomesArquivos.value = target.files ? Array.from(target.files).map((file) => file.name) : [];
  mensagemSucesso.value = null;
  mensagemErro.value = null;
}

async function enviarArquivos() {
  if (!inputArquivos.value?.files?.length) {
    mensagemErro.value = "Selecione pelo menos um arquivo CSV para importar.";
    return;
  }

  enviandoArquivos.value = true;
  mensagemErro.value = null;
  mensagemSucesso.value = null;

  try {
    const response = await uploadCsv(inputArquivos.value.files);
    const quantidade = response.importacoes.length;

    mensagemSucesso.value =
      quantidade === 1
        ? "Importacao iniciada com sucesso. O painel ja entrou em monitoramento acelerado."
        : `${quantidade} importacoes iniciadas com sucesso. O painel ja entrou em monitoramento acelerado.`;

    inputArquivos.value.value = "";
    nomesArquivos.value = [];
    await carregarImportacoes({ silent: true });
    agendarPolling(600);
  } catch (error) {
    mensagemErro.value = normalizarMensagemErro(error, "Falha ao enviar os arquivos.");
  } finally {
    enviandoArquivos.value = false;
  }
}

function deveAtualizarErrosNoPolling(): boolean {
  if (!drawerAberto.value || !importacaoSelecionadaId.value) {
    return false;
  }

  if (!errosSelecionados.value) {
    return true;
  }

  return importacaoSelecionada.value?.status === "processando";
}

function calcularProximoIntervalo(): number {
  if (falhasPollingConsecutivas.value > 0) {
    return Math.min(20000, 2000 * 2 ** (falhasPollingConsecutivas.value - 1));
  }

  if (abaOculta.value) {
    return 12000;
  }

  if (importacaoSelecionada.value?.status === "processando") {
    return 1000;
  }

  if (importacoesProcessando.value > 0) {
    return 1200;
  }

  if (drawerAberto.value) {
    return 5000;
  }

  return 7000;
}

function agendarPolling(delay = calcularProximoIntervalo()) {
  if (pollingTimeoutId !== null) {
    window.clearTimeout(pollingTimeoutId);
  }

  pollingDelayAtual.value = delay;
  pollingTimeoutId = window.setTimeout(() => {
    void executarPolling();
  }, delay);
}

async function executarPolling() {
  if (pollingEmAndamento.value) {
    agendarPolling(1000);
    return;
  }

  pollingEmAndamento.value = true;

  try {
    await carregarImportacoes({ silent: true });

    if (deveAtualizarErrosNoPolling()) {
      await carregarErrosSelecionados({ silent: true });
    }

    falhasPollingConsecutivas.value = 0;
    mensagemErro.value = null;
  } catch (error) {
    falhasPollingConsecutivas.value += 1;
    mensagemErro.value = normalizarMensagemErro(error, "Falha ao atualizar o painel automaticamente.");
  } finally {
    pollingEmAndamento.value = false;
    agendarPolling();
  }
}

async function atualizarAgora() {
  mensagemErro.value = null;

  try {
    await carregarImportacoes();
    if (drawerAberto.value && importacaoSelecionadaId.value) {
      await carregarErrosSelecionados();
    }
    falhasPollingConsecutivas.value = 0;
    mensagemErro.value = null;
    agendarPolling();
  } catch (error) {
    falhasPollingConsecutivas.value += 1;
    mensagemErro.value = normalizarMensagemErro(error, "Falha ao atualizar o painel.");
  }
}

function aoAlterarVisibilidade() {
  abaOculta.value = document.hidden;

  if (!document.hidden) {
    void atualizarAgora();
    return;
  }

  agendarPolling();
}

onMounted(async () => {
  document.addEventListener("visibilitychange", aoAlterarVisibilidade);

  try {
    await carregarImportacoes();
  } catch (error) {
    falhasPollingConsecutivas.value = 1;
    mensagemErro.value = normalizarMensagemErro(error, "Falha ao carregar o painel de importacoes.");
  } finally {
    agendarPolling(importacoesProcessando.value > 0 ? 1000 : 3000);
  }
});

onUnmounted(() => {
  document.removeEventListener("visibilitychange", aoAlterarVisibilidade);

  if (pollingTimeoutId !== null) {
    window.clearTimeout(pollingTimeoutId);
  }
});

function normalizarMensagemErro(error: unknown, fallback: string): string {
  if (error instanceof Error && error.message.trim() !== "") {
    return error.message;
  }

  return fallback;
}
</script>

<template>
  <div class="app-shell">
    <section class="hero-layout">
      <article class="hero-panel">
        <div class="hero-topline">
          <p class="hero-kicker">Painel operacional</p>
          <span class="sync-pill" :data-state="statusSincronizacao">{{ statusSincronizacaoLabel }}</span>
        </div>

        <h1>Centro de controle das importacoes de frete.</h1>
        <p class="hero-text">
          Envie arquivos CSV, acompanhe o processamento concorrente em tempo quase real e navegue
          pelos erros com menos ruido e mais contexto operacional.
        </p>

        <div class="hero-stat-grid">
          <article class="hero-stat-card accent-blue">
            <span>Total de linhas</span>
            <strong>{{ resumoGeral.total }}</strong>
          </article>
          <article class="hero-stat-card accent-teal">
            <span>Validadas</span>
            <strong>{{ resumoGeral.processadas }}</strong>
          </article>
          <article class="hero-stat-card accent-amber">
            <span>Importacoes ativas</span>
            <strong>{{ importacoesProcessando }}</strong>
          </article>
          <article class="hero-stat-card accent-ink">
            <span>Concluidas</span>
            <strong>{{ importacoesConcluidas }}</strong>
          </article>
        </div>

        <div class="ops-grid">
          <article class="ops-card">
            <span>Cadencia atual</span>
            <strong>{{ cadenciaPollingLabel }}</strong>
            <p>{{ descricaoPolling }}</p>
          </article>
          <article class="ops-card">
            <span>Ultima leitura</span>
            <strong>{{ ultimaAtualizacaoLabel }}</strong>
            <p>O frontend evita polling continuo em abas ocultas e reduz ruido quando a fila esta ociosa.</p>
          </article>
          <article class="ops-card">
            <span>Falhas recentes</span>
            <strong>{{ falhasPollingConsecutivas }}</strong>
            <p>Quando a API oscila, o painel aplica backoff progressivo em vez de insistir no mesmo ritmo.</p>
          </article>
        </div>
      </article>

      <section class="upload-panel">
        <div class="upload-head">
          <div>
            <p class="section-kicker">Nova importacao</p>
            <h2>Envie CSVs e monitore cada lote</h2>
          </div>
          <span class="live-badge">{{ importacoes.length }} lote(s) no painel</span>
        </div>

        <label class="upload-dropzone" for="csv-files">
          <input
            id="csv-files"
            ref="inputArquivos"
            type="file"
            accept=".csv,text/csv"
            multiple
            @change="atualizarArquivosSelecionados"
          />
          <strong>Arraste ou selecione um ou mais arquivos CSV</strong>
          <span>O upload responde rapido, e a validacao continua em background sem travar a interface.</span>
        </label>

        <div v-if="nomesArquivos.length" class="file-chip-list">
          <span v-for="nome in nomesArquivos" :key="nome" class="file-chip">{{ nome }}</span>
        </div>

        <div class="schema-panel">
          <span>Campos obrigatorios</span>
          <div class="schema-chip-list">
            <span>origem</span>
            <span>destino</span>
            <span>peso_min</span>
            <span>peso_max</span>
            <span>valor</span>
          </div>
        </div>

        <div class="upload-actions">
          <button class="primary-button" :disabled="enviandoArquivos" @click="enviarArquivos">
            {{ enviandoArquivos ? "Enviando..." : "Importar CSV" }}
          </button>
          <button class="secondary-button" :disabled="carregandoImportacoes || pollingEmAndamento" @click="atualizarAgora">
            Atualizar agora
          </button>
        </div>

        <!-- <p class="helper-copy">
          Campo esperado pela API: <code>files</code> via <code>multipart/form-data</code>.
        </p> -->

        <p v-if="mensagemSucesso" class="feedback success">{{ mensagemSucesso }}</p>
        <p v-if="mensagemErro" class="feedback error">{{ mensagemErro }}</p>
      </section>
    </section>

    <section class="summary-ribbon">
      <article class="summary-card">
        <span>Linhas validas</span>
        <strong>{{ resumoGeral.validas }}</strong>
      </article>
      <article class="summary-card">
        <span>Linhas invalidas</span>
        <strong>{{ resumoGeral.invalidas }}</strong>
      </article>
      <article class="summary-card">
        <span>Arquivos monitorados</span>
        <strong>{{ importacoes.length }}</strong>
      </article>
      <article class="summary-card">
        <span>Faixa de erros aberta</span>
        <strong>{{ drawerAberto ? faixaErrosAtual : "Fechada" }}</strong>
      </article>
    </section>

    <ImportList
      :imports="importacoes"
      :loading="carregandoImportacoes"
      :selected-id="importacaoSelecionadaId"
      @open-errors="abrirErros"
    />

    <ErrorDrawer
      :visible="drawerAberto"
      :loading="drawerCarregando"
      :title="tituloDetalhe"
      :errors="errosDaPaginaAtual"
      :total-errors="totalErrosSelecionados"
      :page="paginaErrosAtual"
      :limit="ERROR_PAGE_SIZE"
      :summary="resumoDetalhe"
      @close="fecharDrawer"
      @change-page="mudarPaginaErros"
    />
  </div>
</template>
