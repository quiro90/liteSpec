"""Mide tokens y tiempo de una corrida a partir de los transcripts de Claude Code.

Uso:
    python medir.py <carpeta_de_corrida> [<otra> ...]

Lee ~/.claude/projects/*/*.jsonl (y los transcripts de subagentes) cuyas
entradas tienen como cwd la carpeta de la corrida. Divide la sesión en etapas
según los mensajes humanos que contienen "ETAPA N" y escribe
resultados/<corrida>/medicion.json.

Tiempo activo: suma de los intervalos entre eventos de la sesión principal,
excepto los que terminan en un mensaje humano o en la respuesta a una
pregunta (AskUserQuestion). Los intervalos largos antes del resultado de una
herramienta se informan como "esperas_sospechosas" (posibles prompts de permiso).
"""
import json
import re
import sys
from collections import defaultdict
from datetime import datetime
from pathlib import Path

BENCH = Path(__file__).resolve().parent
PROJECTS = Path.home() / '.claude' / 'projects'
ETAPA_RE = re.compile(r'ETAPA\s+([1-9])')
HUMAN_TOOLS = {'AskUserQuestion'}
SOSPECHA_SEG = 60
# Pesos relativos al precio de input del mismo modelo (escritura de caché,
# lectura de caché y output según la tarifa estándar de la API).
PESOS = {'input': 1.0, 'cache_creation': 1.25, 'cache_read': 0.1, 'output': 5.0}


def ts(e):
    return datetime.fromisoformat(e['timestamp'].replace('Z', '+00:00'))


def norm(p):
    return str(Path(p)).rstrip('\\/').lower()


def load_entries(run):
    target = norm(run)
    files = []
    for d in PROJECTS.iterdir() if PROJECTS.exists() else []:
        if not d.is_dir():
            continue
        for f in d.glob('*.jsonl'):
            with open(f, encoding='utf8') as fh:
                for i, line in enumerate(fh):
                    if i > 40:
                        break
                    try:
                        cwd = json.loads(line).get('cwd')
                    except ValueError:
                        continue
                    if cwd:
                        if norm(cwd) == target:
                            files.append(f)
                        break
    main, side = [], []
    for f in files:
        for g in [f] + sorted((f.parent / f.stem).rglob('*.jsonl')):
            is_side_file = g != f
            with open(g, encoding='utf8') as fh:
                for line in fh:
                    try:
                        e = json.loads(line)
                    except ValueError:
                        continue
                    if 'timestamp' not in e or e.get('type') not in ('user', 'assistant'):
                        continue
                    e['_side'] = bool(is_side_file or e.get('isSidechain'))
                    (side if e['_side'] else main).append(e)
    main.sort(key=ts)
    side.sort(key=ts)
    return files, main, side


def human_text(e):
    if e.get('type') != 'user' or e.get('isMeta') or 'toolUseResult' in e:
        return None
    c = e.get('message', {}).get('content')
    if isinstance(c, str):
        return c
    if isinstance(c, list):
        if any(b.get('type') == 'tool_result' for b in c if isinstance(b, dict)):
            return None
        return '\n'.join(b.get('text', '') for b in c if isinstance(b, dict))
    return None


def tool_results(e):
    c = e.get('message', {}).get('content')
    if e.get('type') != 'user' or not isinstance(c, list):
        return []
    return [b.get('tool_use_id') for b in c
            if isinstance(b, dict) and b.get('type') == 'tool_result']


def medir(run):
    run = Path(run).resolve()
    files, main, side = load_entries(run)
    if not main:
        raise SystemExit(f'No encontré transcripts con cwd = {run}')

    # Etapas: ventanas de tiempo que empiezan en cada mensaje "ETAPA N".
    marcas = []
    for e in main:
        t = human_text(e)
        if t:
            m = ETAPA_RE.search(t[:400])
            if m:
                marcas.append((ts(e), int(m.group(1))))

    def etapa_de(t):
        actual = 0
        for inicio, n in marcas:
            if t >= inicio:
                actual = n
        return actual

    tool_names = {}
    for e in main + side:
        if e.get('type') == 'assistant':
            for b in e['message'].get('content', []):
                if isinstance(b, dict) and b.get('type') == 'tool_use':
                    tool_names[b['id']] = b.get('name')

    etapas = defaultdict(lambda: {
        'tokens': defaultdict(lambda: defaultdict(int)),
        'tiempo_activo_s': 0.0, 'tiempo_usuario_s': 0.0,
        'esperas_sospechosas': [], 'llamadas_modelo': 0,
        'herramientas': defaultdict(int), 'subagentes_lanzados': 0,
        'mensajes_humanos': 0, 'preguntas_al_usuario': 0,
    })

    vistos = set()
    for e in main + side:
        if e.get('type') != 'assistant':
            continue
        msg = e['message']
        key = msg.get('id') or e.get('requestId') or e.get('uuid')
        if key in vistos:
            continue
        vistos.add(key)
        u = msg.get('usage') or {}
        es_sub = e['_side']
        grupo = ('sub:' if es_sub else 'principal:') + (msg.get('model') or '?')
        s = etapas[etapa_de(ts(e))]
        tk = s['tokens'][grupo]
        tk['input'] += u.get('input_tokens', 0)
        tk['cache_creation'] += u.get('cache_creation_input_tokens', 0)
        tk['cache_read'] += u.get('cache_read_input_tokens', 0)
        tk['output'] += u.get('output_tokens', 0)
        tk['llamadas'] += 1
        if not es_sub:
            s['llamadas_modelo'] += 1

    for e in main + side:
        if e.get('type') == 'assistant':
            s = etapas[etapa_de(ts(e))]
            for b in e['message'].get('content', []):
                if isinstance(b, dict) and b.get('type') == 'tool_use':
                    s['herramientas'][b.get('name')] += 1
                    if b.get('name') in ('Agent', 'Task'):
                        s['subagentes_lanzados'] += 1
                    if b.get('name') in HUMAN_TOOLS:
                        s['preguntas_al_usuario'] += 1

    # Tiempo: solo la línea principal (los subagentes corren dentro de ella).
    for prev, cur in zip(main, main[1:]):
        gap = (ts(cur) - ts(prev)).total_seconds()
        if gap <= 0:
            continue
        s = etapas[etapa_de(ts(cur))]
        texto = human_text(cur)
        respuestas = tool_results(cur)
        if texto is not None:
            s['mensajes_humanos'] += 1
            s['tiempo_usuario_s'] += gap
        elif any(tool_names.get(r) in HUMAN_TOOLS for r in respuestas):
            s['tiempo_usuario_s'] += gap
        else:
            s['tiempo_activo_s'] += gap
            if respuestas and gap > SOSPECHA_SEG:
                nombres = sorted({tool_names.get(r, '?') for r in respuestas})
                s['esperas_sospechosas'].append(
                    {'segundos': round(gap), 'herramientas': nombres,
                     'en': cur['timestamp']})

    salida = {'corrida': run.name, 'transcripts': [str(f) for f in files],
              'etapas': {}}
    for n in sorted(etapas):
        s = etapas[n]
        tokens = {g: dict(v) for g, v in s['tokens'].items()}
        tot = defaultdict(int)
        for v in tokens.values():
            for k, x in v.items():
                tot[k] += x
        nuevos = tot['input'] + tot['cache_creation'] + tot['output']
        ponderado = sum(v.get(k, 0) * w for v in tokens.values()
                        for k, w in PESOS.items())
        salida['etapas'][str(n)] = {
            'tokens_por_modelo': tokens,
            'tokens_total': dict(tot),
            'tokens_nuevos': nuevos,
            'tokens_ponderados': round(ponderado),
            'tiempo_activo_s': round(s['tiempo_activo_s']),
            'tiempo_usuario_s': round(s['tiempo_usuario_s']),
            'esperas_sospechosas': s['esperas_sospechosas'],
            'llamadas_modelo_principal': s['llamadas_modelo'],
            'subagentes_lanzados': s['subagentes_lanzados'],
            'mensajes_humanos': s['mensajes_humanos'],
            'preguntas_al_usuario': s['preguntas_al_usuario'],
            'herramientas': dict(s['herramientas']),
        }
    return salida


def main():
    if len(sys.argv) < 2:
        raise SystemExit(__doc__)
    for run in sys.argv[1:]:
        res = medir(run)
        out = BENCH / 'resultados' / res['corrida']
        out.mkdir(parents=True, exist_ok=True)
        (out / 'medicion.json').write_text(
            json.dumps(res, indent=2, ensure_ascii=False), encoding='utf8')
        print(f"== {res['corrida']}  ({len(res['transcripts'])} transcript/s)")
        for n, s in res['etapas'].items():
            nombre = 'previa' if n == '0' else f'etapa {n}'
            print(f"  {nombre:8} nuevos={s['tokens_nuevos']:>9,}  "
                  f"cache_read={s['tokens_total'].get('cache_read', 0):>11,}  "
                  f"ponderados={s['tokens_ponderados']:>9,}  "
                  f"activo={s['tiempo_activo_s']:>5}s  "
                  f"subagentes={s['subagentes_lanzados']}  "
                  f"sospechas={len(s['esperas_sospechosas'])}")


if __name__ == '__main__':
    sys.stdout.reconfigure(encoding='utf-8')
    main()
