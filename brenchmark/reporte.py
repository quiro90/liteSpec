"""Junta las mediciones y evaluaciones de resultados/ en resultados/REPORTE.md.

Uso:
    python reporte.py
"""
import json
import sys
from pathlib import Path

BENCH = Path(__file__).resolve().parent
RES = BENCH / 'resultados'


def cargar(p):
    return json.loads(p.read_text(encoding='utf8')) if p.exists() else None


def k(n):
    return f'{n / 1000:,.1f}K' if n is not None else '—'


def pct(r):
    if not r or 'error' in r:
        return '—'
    t = r['totales']
    return f"{t['ok']}/{t['ok'] + t['failure'] + t['error']}"


def main():
    filas, modelos, detalle = [], [], []
    for d in sorted(p for p in RES.iterdir() if p.is_dir()):
        med = cargar(d / 'medicion.json') or {'etapas': {}}
        tot = {'nuevos': 0, 'pond': 0, 'cache': 0, 'act': 0, 'sub': 0, 'hum': 0}
        for n in ('1', '2', '3'):
            s = med['etapas'].get(n)
            ev = cargar(d / f'etapa{n}-evaluacion.json')
            if s:
                tot['nuevos'] += s['tokens_nuevos']
                tot['pond'] += s['tokens_ponderados']
                tot['cache'] += s['tokens_total'].get('cache_read', 0)
                tot['act'] += s['tiempo_activo_s']
                tot['sub'] += s['subagentes_lanzados']
                tot['hum'] += max(0, s['mensajes_humanos'] - 1) + s['preguntas_al_usuario']
                for g, v in s['tokens_por_modelo'].items():
                    modelos.append(f"| {d.name} | {n} | {g} | {k(v.get('input', 0) + v.get('cache_creation', 0))} "
                                   f"| {k(v.get('cache_read', 0))} | {k(v.get('output', 0))} | {v.get('llamadas', 0)} |")
            if s or ev:
                detalle.append(
                    f"| {d.name} | {n} | {k(s['tokens_nuevos']) if s else '—'} "
                    f"| {k(s['tokens_ponderados']) if s else '—'} "
                    f"| {s['tiempo_activo_s'] if s else '—'} "
                    f"| {len(s['esperas_sospechosas']) if s else '—'} "
                    f"| {pct(ev['tests_ocultos']) if ev else '—'} "
                    f"| {pct(ev['suite_del_repo']) if ev else '—'} "
                    f"| {ev['specs']['palabras'] if ev else '—'} |")
        ev3 = cargar(d / 'etapa3-evaluacion.json')
        docs = '—'
        if ev3 and 'documentacion' in ev3:
            docs = f"{sum(ev3['documentacion'].values())}/{len(ev3['documentacion'])}"
        filas.append(
            f"| {d.name} | {k(tot['nuevos'])} | {k(tot['pond'])} | {k(tot['cache'])} "
            f"| {tot['act'] // 60}m{tot['act'] % 60:02d}s | {tot['sub']} | {tot['hum']} "
            f"| {pct(ev3['tests_ocultos']) if ev3 else '—'} "
            f"| {ev3['specs']['palabras'] if ev3 else '—'} "
            f"| {('+%d' % ev3['diff']['lineas_agregadas']) if ev3 else '—'} | {docs} |")

    md = [
        '# Reporte del benchmark', '',
        '## Resumen por corrida (etapas 1 a 3)', '',
        '| Corrida | Tokens nuevos | Ponderados | Lectura de caché | Tiempo activo | Subagentes | Intervenciones | Ocultos final | Palabras de spec | Líneas | Docs |',
        '|---|---|---|---|---|---|---|---|---|---|---|', *filas, '',
        '*Tokens nuevos* = input + escritura de caché + output. *Ponderados* = input×1 + escritura×1,25 + lectura×0,1 + output×5, '
        'sin distinguir modelos. *Intervenciones* = mensajes tuyos después del prompt de cada etapa más preguntas del agente.', '',
        '## Por etapa', '',
        '| Corrida | Etapa | Tokens nuevos | Ponderados | Activo (s) | Esperas sospechosas | Ocultos | Suite del repo | Palabras de spec |',
        '|---|---|---|---|---|---|---|---|---|', *detalle, '',
        '## Tokens por modelo', '',
        '| Corrida | Etapa | Modelo | Input + escritura | Lectura de caché | Output | Llamadas |',
        '|---|---|---|---|---|---|---|', *modelos, '',
    ]
    (RES / 'REPORTE.md').write_text('\n'.join(md), encoding='utf8')
    print(f"Escrito {RES / 'REPORTE.md'}")


if __name__ == '__main__':
    sys.stdout.reconfigure(encoding='utf-8')
    main()
