import type { components } from '../api/generated';
import type { SearchRequest, SearchResult } from '../features/search/api';

type Schema = components['schemas'];
type Sample = { id: number; language: number; text: string; alternative?: string; definition?: string; note?: string };

const examples: Sample[] = [
  { id: 1, language: 0, text: 'Give me a heads-up.', alternative: 'Give someone a heads-up',
    definition: 'Let someone know about something before it happens.', note: 'Useful when asking a coworker for advance notice.' },
  { id: 2, language: 0, text: 'Keep me posted.', definition: 'Keep someone updated as things change.' },
  { id: 3, language: 0, text: 'Let’s go over the notes.', definition: 'Review something together.' },
  { id: 4, language: 0, text: 'I’ll keep that in mind.' },
  { id: 5, language: 1, text: 'またあとで。', definition: 'See you later.' },
  { id: 6, language: 2, text: 'Mình sẽ xem lại.' },
];

const id = (number: number) => `00000000-0000-4000-8000-${number.toString().padStart(12, '0')}`;
const active = { ownState: 'active', effectiveState: 'active' } as const;

export const sampleCatalog: Schema['Catalog'] = {
  languages: [
    { id: id(101), code: 'en', label: 'English' },
    { id: id(102), code: 'ja', label: 'Japanese' },
    { id: id(103), code: 'vi', label: 'Vietnamese' },
  ],
  knowledgeTypes: [{ id: id(104), code: 'sentence', label: 'Sentence' }],
  dimensions: [
    { id: id(201), code: 'tone', label: 'Tone', maxValues: 1, usageInherits: true, vocabularyPolicy: 'fixed' },
    { id: id(202), code: 'topic', label: 'Topic', maxValues: null, usageInherits: false, vocabularyPolicy: 'user_managed' },
  ],
  relationshipTypes: [],
  values: [
    { id: id(301), dimensionId: id(201), label: 'Neutral', definition: 'Neither marked informal nor formal.',
      origin: 'system', status: 'active', languageIds: [], revisionId: id(801) },
    { id: id(302), dimensionId: id(202), label: 'Work', definition: 'Meetings, projects, and communication at work.',
      origin: 'custom', status: 'active', languageIds: [], revisionId: id(802) },
  ],
  enabledPhase: 'P0',
};

function summary(example: Sample): Schema['ItemSummary'] {
  return { id: id(example.id), canonicalText: example.text, languageId: sampleCatalog.languages[example.language].id,
    typeIds: [sampleCatalog.knowledgeTypes[0].id], revisionId: id(500 + example.id), ...active };
}

export function sampleItem(itemId: string): Schema['ItemDetail'] | undefined {
  const example = examples.find(row => id(row.id) === itemId);
  if (!example) return;
  const item = summary(example);
  const forms = [{ id: id(510 + example.id), text: example.text, canonical: true, revisionId: item.revisionId }];
  if (example.alternative) forms.push({ id: id(520 + example.id), text: example.alternative, canonical: false, revisionId: item.revisionId });
  const meanings = example.definition ? [{
    id: id(600 + example.id), itemId, definition: example.definition, notes: example.note, revisionId: item.revisionId, ...active,
  }] : [];
  const relationships: Schema['Relationship'][] = example.id === 1 ? [{
    id: id(701), typeId: id(700), source: { id: itemId, kind: 'item' }, target: { id: id(2), kind: 'item' },
    otherEndpoint: { id: id(2), kind: 'item' }, explanation: 'Both expressions help someone stay informed.',
    displayLabel: 'Related expression', reviewNeeded: false, revisionId: id(702),
  }] : [];
  return { item, forms: { items: forms }, meanings: { items: meanings }, captures: { items: [] }, relationships: { items: relationships } };
}

export function sampleSearch(request: SearchRequest): SearchResult {
  const query = request.query?.trim().toLowerCase() ?? '';
  const items: SearchResult['items'] = [];
  for (const example of examples) {
    const item = summary(example);
    if (request.languageIds?.length && !request.languageIds.includes(item.languageId)) continue;
    if (request.enrichmentFilter === 'without_meaning' && example.definition) continue;

    let match: Schema['Match'];
    if (!query) {
      match = { kind: 'canonical', matchType: 'filter', excerpt: example.text };
    } else if (request.mode !== 'meaning_usage' && example.text.toLowerCase().includes(query)) {
      match = { kind: 'canonical', matchType: 'partial', excerpt: example.text };
    } else if (request.mode !== 'meaning_usage' && example.alternative?.toLowerCase().includes(query)) {
      match = { kind: 'alternative', matchType: 'partial', excerpt: example.alternative };
    } else if (request.mode !== 'form' && example.definition?.toLowerCase().includes(query)) {
      match = { kind: 'definition', matchType: 'partial', excerpt: example.definition, context: { id: id(600 + example.id), kind: 'meaning' } };
    } else {
      continue;
    }
    items.push({ item, matches: [match], matchedContexts: match.context ? [match.context] : [], rank: items.length + 1 });
  }
  return { items };
}

export function sampleDuplicate(text: string, languageId: string) {
  const term = text.trim().toLowerCase();
  const match = examples.find(example => summary(example).languageId === languageId
    && [example.text, example.alternative].some(form => form?.toLowerCase() === term));
  return match ? summary(match).canonicalText : undefined;
}
