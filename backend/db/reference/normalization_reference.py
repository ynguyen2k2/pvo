"""Proposed PVO NFC + whitespace baseline. Original input is stored separately.
Not a stemmer, translator, or identity equivalence algorithm. Preserve case and punctuation.
"""
import re
import unicodedata

def canonical(text: str) -> str:
    text = unicodedata.normalize('NFC', text.replace('\r\n','\n').replace('\r','\n'))
    # Unicode whitespace except LF: normalize within lines, preserve interior line breaks.
    text = '\n'.join(re.sub(r'[^\S\n]+',' ',line).strip(' ') for line in text.split('\n')).strip('\n')
    if not text or not text.strip():
        raise ValueError('nonempty canonical text required')
    if '\x00' in text:
        raise ValueError('NUL not supported by PostgreSQL text')
    return text

if __name__ == '__main__':
    pairs = [('  take\t off  ','take off'),('cafe\u0301','caf\u00e9'),('US','US'),('us','us'),('don\u2019t','don\u2019t'),('don\'t','don\'t'),('A: Hi.\r\n B: Hello.','A: Hi.\nB: Hello.'),('color','color'),('colour','colour'),('\u65e5\u672c\u8a9e','\u65e5\u672c\u8a9e'),('A\n\nB','A\n\nB')]
    for raw,want in pairs:
        assert canonical(raw)==want,(raw,want,canonical(raw))
        assert canonical(canonical(raw))==want
    for bad in ('',' \n\t ','a\x00b'):
        try: canonical(bad)
        except ValueError: pass
        else: raise AssertionError('invalid input accepted')
    print(f'{len(pairs)} valid fixtures (plus idempotence), 3 rejected invalid fixtures: PASS')
