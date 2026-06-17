export interface Importacao {
  id: string;
  arquivo: string;
  status: "pendente" | "processando" | "concluido" | "erro";
  total: number;
  validas: number;
  invalidas: number;
  processadas: number;
  percentual: number;
  inicio_em: string;
  fim_em?: string;
  mensagem?: string;
}

export interface LinhaErro {
  linha: number;
  dados: Record<string, string>;
  motivo: string;
}

export interface LinhaValida {
  linha: number;
  dados: Record<string, string>;
}

export interface ErrosResponse {
  id: string;
  arquivo: string;
  total: number;
  page: number;
  limit: number;
  erros: LinhaErro[];
}

export interface ValidasResponse {
  id: string;
  arquivo: string;
  validas: number;
  linhas: LinhaValida[];
}

export interface UploadResponse {
  importacoes: Importacao[];
}

export interface BuscarErrosParams {
  page?: number;
  limit?: number;
}

const apiBaseUrl = (import.meta.env.VITE_API_BASE_URL ?? "").replace(/\/$/, "");

export async function uploadCsv(files: FileList): Promise<UploadResponse> {
  const formData = new FormData();
  Array.from(files).forEach((file) => {
    formData.append("files", file);
  });

  return request<UploadResponse>("/api/importar", {
    method: "POST",
    body: formData
  });
}

export async function listarImportacoes(): Promise<Importacao[]> {
  return request<Importacao[]>("/api/importacoes", {
    cache: "no-store"
  });
}

export async function buscarErros(id: string, params: BuscarErrosParams = {}): Promise<ErrosResponse> {
  const searchParams = new URLSearchParams();

  if (params.page) {
    searchParams.set("page", String(params.page));
  }

  if (params.limit) {
    searchParams.set("limit", String(params.limit));
  }

  const query = searchParams.toString();
  const path = `/api/importacoes/${id}/erros${query ? `?${query}` : ""}`;

  return request<ErrosResponse>(path, {
    cache: "no-store"
  });
}

export function getExportarValidasUrl(id: string): string {
  return `${apiBaseUrl}/api/importacoes/${encodeURIComponent(id)}/validas`;
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(`${apiBaseUrl}${path}`, init);
  if (!response.ok) {
    const mensagem = await extrairMensagemErro(response);
    throw new Error(mensagem);
  }

  return response.json() as Promise<T>;
}

async function extrairMensagemErro(response: Response): Promise<string> {
  try {
    const payload = (await response.json()) as { erro?: string };
    if (payload.erro) {
      return payload.erro;
    }
  } catch {
  }

  return `falha na requisicao: ${response.status}`;
}
