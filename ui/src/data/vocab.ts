import { toDateKey } from '../utils/date'

export interface VocabEntrySummary {
  id: string
  term: string
  phonetic: string
  meaning: string
  source: string
  addedAt: string
}

export interface VocabDefinition {
  partOfSpeech: string
  meaning: string
}

export interface VocabEntryDetail {
  term: string
  phonetic: string
  source: string
  audioUrl: string
  definitions: readonly VocabDefinition[]
  examples: readonly string[]
}

export const currentEntry: VocabEntryDetail = {
  term: 'serendipity',
  phonetic: '/ˌserənˈdɪpəti/',
  source: 'Free Dictionary',
  audioUrl: 'https://api.dictionaryapi.dev/media/pronunciations/en/serendipity-us.mp3',
  definitions: [
    { partOfSpeech: 'noun', meaning: '意外发现美好事物的运气；机缘巧合' },
    {
      partOfSpeech: 'noun',
      meaning: 'The occurrence of events by chance in a happy or beneficial way.',
    },
  ],
  examples: [
    'A fortunate stroke of serendipity brought the two old friends together.',
    'Many scientific discoveries are the result of serendipity.',
  ],
}

type EntrySeed = readonly [
  term: string,
  phonetic: string,
  meaning: string,
  source: string,
  daysAgo: number,
]

const seeds: readonly EntrySeed[] = [
  ['serendipity', '/ˌserənˈdɪpəti/', '意外发现美好事物的运气；机缘巧合', 'Free Dictionary', 0],
  ['petrichor', '/ˈpetrɪkɔːr/', '雨后泥土的清新气味', 'Free Dictionary', 0],
  ['氤氲', '/yīn yūn/', '形容烟气、云气弥漫', 'Wiktionary 中文', 0],
  ['ephemeral', '/ɪˈfemərəl/', '短暂的；转瞬即逝的', 'Free Dictionary', 1],
  ['resilient', '/rɪˈzɪliənt/', '有韧性的；能迅速恢复的', 'Free Dictionary', 1],
  ['luminous', '/ˈluːmɪnəs/', '发光的；明亮的', 'Free Dictionary', 2],
  ['旖旎', '/yǐ nǐ/', '柔和美好；风光旖旎', 'Wiktionary 中文', 2],
  ['serene', '/səˈriːn/', '安详的；宁静的', 'Free Dictionary', 3],
  ['tenacious', '/təˈneɪʃəs/', '顽强的；坚韧的', 'Free Dictionary', 3],
  ['tranquil', '/ˈtræŋkwɪl/', '宁静的；平静的', 'Free Dictionary', 4],
  ['wanderlust', '/ˈwɒndəlʌst/', '漫游癖；旅行欲望', 'Free Dictionary', 4],
  ['meticulous', '/məˈtɪkjələs/', '一丝不苟的；细致的', 'Free Dictionary', 5],
  ['mellifluous', '/məˈlɪfluəs/', '悦耳的；流畅的', 'Free Dictionary', 5],
  ['ubiquitous', '/juːˈbɪkwɪtəs/', '无处不在的', 'Free Dictionary', 6],
  ['eloquent', '/ˈeləkwənt/', '雄辩的；有说服力的', 'Free Dictionary', 6],
  ['epiphany', '/ɪˈpɪfəni/', '顿悟；灵光一现', 'Free Dictionary', 7],
  ['ineffable', '/ɪnˈefəbəl/', '难以言表的；不可名状的', 'Free Dictionary', 7],
  ['solace', '/ˈsɒlɪs/', '安慰；慰藉', 'Free Dictionary', 8],
  ['candid', '/ˈkændɪd/', '坦率的；直言不讳的', 'Free Dictionary', 8],
  ['benevolent', '/bəˈnevələnt/', '仁慈的；乐善好施的', 'Free Dictionary', 9],
  ['reverie', '/ˈrevəri/', '幻想；白日梦', 'Free Dictionary', 9],
  ['pragmatic', '/præɡˈmætɪk/', '务实的；实用主义的', 'Free Dictionary', 10],
  ['halcyon', '/ˈhælsiən/', '宁静的；美好的', 'Free Dictionary', 10],
  ['nostalgia', '/nɒˈstældʒə/', '怀旧；思乡', 'Free Dictionary', 11],
  ['zenith', '/ˈziːnɪθ/', '顶点；巅峰', 'Free Dictionary', 11],
  ['euphoria', '/juːˈfɔːriə/', '极度兴奋；欣快', 'Free Dictionary', 12],
  ['alacrity', '/əˈlækrəti/', '敏捷；欣然', 'Free Dictionary', 12],
  ['ambiguous', '/æmˈbɪɡjuəs/', '模棱两可的；含糊不清的', 'Free Dictionary', 13],
  ['cogent', '/ˈkəʊdʒənt/', '有说服力的；令人信服的', 'Free Dictionary', 13],
  ['diligent', '/ˈdɪlɪdʒənt/', '勤奋的；尽职的', 'Free Dictionary', 14],
  ['lucid', '/ˈluːsɪd/', '清晰的；易懂的', 'Free Dictionary', 14],
  ['versatile', '/ˈvɜːsətaɪl/', '多才多艺的；通用的', 'Free Dictionary', 16],
  ['empathy', '/ˈempəθi/', '共情；同理心', 'Free Dictionary', 16],
  ['profound', '/prəˈfaʊnd/', '深刻的；意义深远的', 'Free Dictionary', 18],
  ['whimsical', '/ˈwɪmzɪkəl/', '异想天开的；古怪有趣的', 'Free Dictionary', 18],
  ['subtle', '/ˈsʌtl/', '微妙的；细微的', 'Free Dictionary', 20],
  ['缱绻', '/qiǎn quǎn/', '情意缠绵，难舍难分', 'Wiktionary 中文', 20],
  ['radiant', '/ˈreɪdiənt/', '容光焕发的；光芒四射的', 'Free Dictionary', 22],
  ['vivid', '/ˈvɪvɪd/', '生动的；鲜明的', 'Free Dictionary', 22],
  ['quaint', '/kweɪnt/', '古雅的；奇特有趣的', 'Free Dictionary', 24],
  ['obsolete', '/ˈɒbsəliːt/', '过时的；废弃的', 'Free Dictionary', 24],
  ['acknowledge', '/əkˈnɒlɪdʒ/', '承认；确认收到', 'Free Dictionary', 27],
  ['facilitate', '/fəˈsɪlɪteɪt/', '促进；使便利', 'Free Dictionary', 27],
  ['mitigate', '/ˈmɪtɪɡeɪt/', '减轻；缓和', 'Free Dictionary', 30],
  ['scrutinize', '/ˈskruːtənaɪz/', '仔细审查', 'Free Dictionary', 30],
  ['astute', '/əˈstjuːt/', '精明的；敏锐的', 'Free Dictionary', 34],
  ['bucolic', '/bjuːˈkɒlɪk/', '乡村的；田园的', 'Free Dictionary', 34],
  ['踟蹰', '/chí chú/', '心里迟疑，要走不走的样子', 'Wiktionary 中文', 38],
  ['彳亍', '/chì chù/', '慢步行走；走走停停', 'Wiktionary 中文', 38],
  ['蹉跎', '/cuō tuó/', '光阴白白地过去', 'Wiktionary 中文', 42],
]

function dateOf(daysAgo: number): string {
  const date = new Date()
  date.setHours(12, 0, 0, 0)
  date.setDate(date.getDate() - daysAgo)
  return toDateKey(date)
}

export const entries: readonly VocabEntrySummary[] = seeds.map(
  ([term, phonetic, meaning, source, daysAgo]) => ({
    id: term,
    term,
    phonetic,
    meaning,
    source,
    addedAt: dateOf(daysAgo),
  }),
)
