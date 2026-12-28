"""Join tag-specific notes and installation template."""
import pathlib
import re
import sys

def compose(folder, tag):
    if not re.fullmatch(r'v[0-9][A-Za-z0-9._-]{0,99}', tag):
        raise ValueError('Invalid release tag')
    template = (folder/'template.md').read_text(encoding='utf-8').replace('{{VERSION}}',tag)
    path = folder / (tag+'.md')
    notes = path.read_text(encoding='utf-8-sig').strip() if path.is_file() else ''
    if not notes:
        print(f'::warning::{path} missing or empty; using common template')
    return (notes+'\n\n' if notes else '')+template.rstrip()+'\n'

if __name__=='__main__':
    pathlib.Path('release-body.md').write_text(compose(pathlib.Path('docs/release-notes'),sys.argv[1]),encoding='utf-8')
