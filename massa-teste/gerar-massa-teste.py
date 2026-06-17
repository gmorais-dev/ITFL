#!/usr/bin/env python3
"""Gera CSV de tabelas de frete com erros propositais para teste de validação."""

import random
import os
import csv

CIDADES = [
    "SAO PAULO", "RIO DE JANEIRO", "BELO HORIZONTE", "CURITIBA",
    "PORTO ALEGRE", "FLORIANOPOLIS", "CAMPINAS", "SANTOS",
    "MANAUS", "BELEM", "RECIFE", "SALVADOR", "GOIANIA",
    "BRASILIA", "VITORIA", "NATAL", "FORTALEZA", "LONDRINA"
]

FAIXAS_PESO = [(0, 5), (5, 10), (10, 30), (30, 50), (50, 100), (100, 500), (500, 1000)]


def gerar_linha_valida():
    origem = random.choice(CIDADES)
    destino = random.choice([c for c in CIDADES if c != origem])
    peso_min, peso_max = random.choice(FAIXAS_PESO)
    valor = round(random.uniform(15, 500), 2)
    return [origem, destino, str(peso_min), str(peso_max), str(valor)]


def gerar_linha_campo_vazio():
    linha = gerar_linha_valida()
    campo = random.choice([0, 1])  # origem ou destino
    linha[campo] = ""
    return linha


def gerar_linha_peso_invertido():
    origem = random.choice(CIDADES)
    destino = random.choice([c for c in CIDADES if c != origem])
    peso_min = random.randint(20, 100)
    peso_max = random.randint(1, peso_min - 1)
    valor = round(random.uniform(15, 500), 2)
    return [origem, destino, str(peso_min), str(peso_max), str(valor)]


def gerar_linha_valor_invalido():
    linha = gerar_linha_valida()
    linha[4] = str(random.choice([0, -1, -5.5, -100]))
    return linha


def gerar_linha_peso_negativo():
    linha = gerar_linha_valida()
    linha[2] = str(random.randint(-10, -1))
    return linha


def main():
    os.chdir(os.path.dirname(os.path.abspath(__file__)))

    total = 5000
    # ~80% válidas, ~20% com erros variados
    erros_qtd = int(total * 0.2)
    validas_qtd = total - erros_qtd

    linhas = []

    # Gerar linhas válidas
    for _ in range(validas_qtd):
        linhas.append(gerar_linha_valida())

    # Gerar erros distribuídos
    geradores_erro = [
        gerar_linha_campo_vazio,
        gerar_linha_peso_invertido,
        gerar_linha_valor_invalido,
        gerar_linha_peso_negativo,
    ]
    for _ in range(erros_qtd):
        gerador = random.choice(geradores_erro)
        linhas.append(gerador())

    # Adicionar duplicatas (pegar ~100 linhas válidas e repetir)
    duplicatas = random.sample(linhas[:validas_qtd], min(100, validas_qtd))
    linhas.extend(duplicatas)

    # Embaralhar
    random.shuffle(linhas)

    # Escrever CSV
    arquivo = "tabela_frete_teste.csv"
    with open(arquivo, "w", newline="") as f:
        writer = csv.writer(f)
        writer.writerow(["origem", "destino", "peso_min", "peso_max", "valor"])
        writer.writerows(linhas)

    total_final = len(linhas)
    print(f"? Gerado: {arquivo}")
    print(f"  Total: {total_final} linhas")
    print(f"  ~{validas_qtd} válidas, ~{erros_qtd} com erro, ~{len(duplicatas)} duplicatas")
    print(f"\nTipos de erro incluídos:")
    print(f"  - Campo vazio (origem/destino)")
    print(f"  - peso_max < peso_min")
    print(f"  - valor <= 0")
    print(f"  - peso negativo")
    print(f"  - Linhas duplicadas")


if __name__ == "__main__":
    main()