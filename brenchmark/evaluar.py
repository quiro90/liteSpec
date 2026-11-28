"""Evalúa el resultado de una corrida después de una etapa.

Uso:
    python evaluar.py <carpeta_de_corrida> --etapa N [--ocultos RUTA]

- Corre los tests ocultos que aplican hasta la etapa N (copiados a una
  carpeta temporal fuera de la corrida; el agente nunca los ve).
- Corre la suite propia del repositorio (la original más la que agregó el agente).
- Mide el tamaño del diff respecto del commit base y de los artefactos de spec.
- En la etapa 3 revisa la documentación pedida.

Escribe resultados/<corrida>/etapa<N>-evaluacion.json.
"""
import argparse
import json
import sys
import os
import re
import shutil
import subprocess
import tempfile
import xml.etree.ElementTree as ET
from pathlib import Path

BENCH = Path(__file__).resolve().parent
OCULTOS = BENCH.parent.parent / 'liteSpec-bench-privado' / 'tests_ocultos'
POR_ETAPA = {1: ['test_e1_indices.py'],
             2: ['test_e1_indices.py', 'test_e2_lazy_compuesto.py'],
             3: ['test_e1_indices.py', 'test_e2_lazy_compuesto.py',
                 'test_e3_integracion.py']}
SPEC_DIRS = ['openspec', '.litespec']


def run_pytest(python, cwd, args, env=None, timeout=600):
    with tempfile.TemporaryDirectory() as tmp:
        xml = Path(tmp) / 'r.xml'
        cmd = [str(python), '-m', 'pytest', '-q', '-o', 'addopts=',
               '-p', 'no:cacheprovider', f'--junitxml={xml}', *args]
        try:
            p = subprocess.run(cmd, cwd=cwd, env=env, capture_output=True,
                               text=True, timeout=timeout)
        except subprocess.TimeoutExpired:
            return {'error': 'timeout'}
        if not xml.exists():
            return {'error': (p.stdout + p.stderr)[-1500:]}
        casos = []
        for tc in ET.parse(xml).getroot().iter('testcase'):
            estado = 'ok'
            for tag in ('failure', 'error', 'skipped'):
                if tc.find(tag) is not None:
                    estado = tag
            casos.append({'test': f"{tc.get('classname')}.{tc.get('name')}",
                          'estado': estado})
    tot = {k: sum(c['estado'] == k for c in casos)
           for k in ('ok', 'failure', 'error', 'skipped')}
    ejecutados = tot['ok'] + tot['failure'] + tot['error']
    return {'totales': tot,
            'porcentaje_ok': round(100 * tot['ok'] / ejecutados, 1) if ejecutados else 0.0,
            'fallos': [c['test'] for c in casos if c['estado'] in ('failure', 'error')]}


def git(run, *args):
    return subprocess.run(['git', *args], cwd=run, capture_output=True,
                          text=True, encoding='utf8').stdout


def diff_stats(run):
    stat = git(run, 'diff', '--shortstat', 'bench-base')
    nums = {k: int(v) for v, k in re.findall(r'(\d+) (file|insertion|deletion)', stat)}
    nuevos = [f for f in git(run, 'ls-files', '--others', '--exclude-standard').splitlines()]
    lineas_nuevas = 0
    for f in nuevos:
        try:
            lineas_nuevas += sum(1 for _ in open(run / f, encoding='utf8', errors='ignore'))
        except OSError:
            pass
    codigo = [f for f in git(run, 'diff', '--name-only', 'bench-base').splitlines() + nuevos
              if f.endswith('.py')]
    return {'archivos_modificados': nums.get('file', 0),
            'lineas_agregadas': nums.get('insertion', 0) + lineas_nuevas,
            'lineas_borradas': nums.get('deletion', 0),
            'archivos_nuevos': len(nuevos),
            'archivos_python_tocados': sorted(set(codigo))}


def spec_stats(run):
    archivos = []
    for d in SPEC_DIRS:
        base = run / d
        if base.exists():
            archivos += [p for p in base.rglob('*.md') if p.is_file()]
    palabras = chars = 0
    detalle = []
    for p in sorted(archivos):
        t = p.read_text(encoding='utf8', errors='ignore')
        if not t.strip():
            continue
        palabras += len(t.split())
        chars += len(t)
        detalle.append({'archivo': str(p.relative_to(run)), 'palabras': len(t.split())})
    return {'archivos': len(detalle), 'palabras': palabras,
            'tokens_aprox': chars // 4, 'detalle': detalle}


def docs_check(run):
    usage = (run / 'docs' / 'usage.rst').read_text(encoding='utf8', errors='ignore')
    changelog_diff = git(run, 'diff', 'bench-base', '--', 'docs/changelog.rst')
    return {'usage_menciona_create_index': 'create_index' in usage,
            'usage_menciona_search_index': 'search_index' in usage,
            'changelog_actualizado': bool(changelog_diff.strip())}


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('corrida')
    ap.add_argument('--etapa', type=int, required=True, choices=[1, 2, 3])
    ap.add_argument('--ocultos', default=str(OCULTOS))
    a = ap.parse_args()

    run = Path(a.corrida).resolve()
    python = run / '.venv' / 'Scripts' / 'python.exe'
    if not python.exists():
        python = run / '.venv' / 'bin' / 'python'
    ocultos = Path(a.ocultos)
    if not ocultos.exists():
        raise SystemExit(f'No encuentro los tests ocultos en {ocultos}')

    with tempfile.TemporaryDirectory() as tmp:
        tmp = Path(tmp)
        for f in ['conftest.py', 'bench_helpers.py'] + POR_ETAPA[a.etapa]:
            shutil.copy(ocultos / f, tmp / f)
        env = dict(os.environ, PYTHONPATH=str(run), PYTHONDONTWRITEBYTECODE='1')
        ocultos_res = run_pytest(python, tmp, ['--rootdir', str(tmp), str(tmp)], env=env)

    propios = run_pytest(python, run, ['tests'],
                         env=dict(os.environ, PYTHONDONTWRITEBYTECODE='1'))

    res = {'corrida': run.name, 'etapa': a.etapa,
           'tests_ocultos': ocultos_res, 'suite_del_repo': propios,
           'diff': diff_stats(run), 'specs': spec_stats(run)}
    if a.etapa == 3:
        res['documentacion'] = docs_check(run)

    out = BENCH / 'resultados' / run.name
    out.mkdir(parents=True, exist_ok=True)
    (out / f'etapa{a.etapa}-evaluacion.json').write_text(
        json.dumps(res, indent=2, ensure_ascii=False), encoding='utf8')

    def linea(r):
        if 'error' in r:
            return 'ERROR ' + r['error'][:300]
        t = r['totales']
        return f"{t['ok']} ok / {t['failure'] + t['error']} fallan ({r['porcentaje_ok']}%)"

    print(f'== {run.name} etapa {a.etapa}')
    print('  tests ocultos :', linea(ocultos_res))
    print('  suite del repo:', linea(propios))
    print(f"  diff          : +{res['diff']['lineas_agregadas']} -{res['diff']['lineas_borradas']}")
    print(f"  specs         : {res['specs']['archivos']} archivos, {res['specs']['palabras']} palabras")
    if 'documentacion' in res:
        print('  documentación :', res['documentacion'])


if __name__ == '__main__':
    sys.stdout.reconfigure(encoding='utf-8')
    main()
