package language

type vocabPreset struct {
	Term         string
	Phonetic     string
	PartOfSpeech string
	Meaning      string
	Example      string
	Topic        string
	Status       string
	Proficiency  float64
}

type grammarPreset struct {
	Category     string
	Title        string
	Summary      string
	ExampleNote  string
	Difficulty   int
	MasteryScore float64
}

type languageTemplate struct {
	LanguageCode    string
	LanguageName    string
	CurrentLevel    string
	TargetLevel     string
	BaseVocabSize   int
	TargetVocabSize int
	ListeningScore  float64
	SpeakingScore   float64
	ReadingScore    float64
	WritingScore    float64
	Vocab           []vocabPreset
	Grammar         []grammarPreset
}

var builtinTemplates = map[string]languageTemplate{
	"en_kid": {
		LanguageCode:    "en",
		LanguageName:    "英语 (少儿 English)",
		CurrentLevel:    "A1",
		TargetLevel:     "A2",
		BaseVocabSize:   300,
		TargetVocabSize: 1500,
		ListeningScore:  65,
		SpeakingScore:   60,
		ReadingScore:    70,
		WritingScore:    55,
		Vocab: []vocabPreset{
			{Term: "curious", Phonetic: "/ˈkjʊəriəs/", PartOfSpeech: "adj.", Meaning: "好奇的，求知欲强的", Example: "The curious boy asked many questions about stars.", Topic: "性格与品格", Status: StatusMastered, Proficiency: 85},
			{Term: "adventure", Phonetic: "/ədˈventʃər/", PartOfSpeech: "n.", Meaning: "冒险，奇遇", Example: "Reading a book is like going on an adventure.", Topic: "故事绘本", Status: StatusFamiliar, Proficiency: 70},
			{Term: "collaborate", Phonetic: "/kəˈlæbəreɪt/", PartOfSpeech: "v.", Meaning: "合作，协作", Example: "We collaborate on our science project at school.", Topic: "校园生活", Status: StatusLearning, Proficiency: 45},
			{Term: "discover", Phonetic: "/dɪˈskʌvər/", PartOfSpeech: "v.", Meaning: "发现，探索", Example: "Scientists discover new species in the ocean.", Topic: "自然科学", Status: StatusMastered, Proficiency: 90},
			{Term: "imagination", Phonetic: "/ɪˌmædʒɪˈneɪʃn/", PartOfSpeech: "n.", Meaning: "想象力", Example: "Drawing helps children develop their imagination.", Topic: "艺术与思维", Status: StatusNew, Proficiency: 20},
			{Term: "persevere", Phonetic: "/ˌpɜːrsəˈvɪr/", PartOfSpeech: "v.", Meaning: "坚持不懈", Example: "Even when math is hard, she chooses to persevere.", Topic: "性格与品格", Status: StatusLearning, Proficiency: 40},
		},
		Grammar: []grammarPreset{
			{Category: "基础词法", Title: "可数名词与不可数名词复数变化", Summary: "掌握规则复数 (-s/-es/-ies) 与常见不规则复数 (children, teeth, mice) 及量词搭配。", ExampleNote: "two loaves of bread / three children", Difficulty: 1, MasteryScore: 85},
			{Category: "核心时态", Title: "一般现在时与第三人称单数", Summary: "表示经常性动作或客观事实；主语为 he/she/it 时动词加 -s/-es，疑问句借助 does。", ExampleNote: "She reads English storybooks every night.", Difficulty: 1, MasteryScore: 80},
			{Category: "核心时态", Title: "现在进行时 (be + doing)", Summary: "表示此时此刻正在进行的动作，注意去 e 加 ing 与双写尾字母规则。", ExampleNote: "They are listening to BBC Learning English now.", Difficulty: 1, MasteryScore: 75},
			{Category: "核心时态", Title: "一般过去时与不规则动词表", Summary: "表示过去发生的动作，掌握 went/saw/took/wrote 等核心不规则过去式。", ExampleNote: "We went to the science museum last Saturday.", Difficulty: 2, MasteryScore: 65},
			{Category: "句型结构", Title: "形容词比较级与最高级", Summary: "单音节加 -er/-est，多音节加 more/most，以及 good-better-best 等不规则变化。", ExampleNote: "This puzzle is more interesting than that one.", Difficulty: 2, MasteryScore: 60},
		},
	},
	"en_adult": {
		LanguageCode:    "en",
		LanguageName:    "英语 (English)",
		CurrentLevel:    "B2",
		TargetLevel:     "C1",
		BaseVocabSize:   4500,
		TargetVocabSize: 8000,
		ListeningScore:  72,
		SpeakingScore:   65,
		ReadingScore:    85,
		WritingScore:    70,
		Vocab: []vocabPreset{
			{Term: "resilient", Phonetic: "/rɪˈzɪliənt/", PartOfSpeech: "adj.", Meaning: "有韧性的，能快速恢复的（架构容错）", Example: "We designed a resilient distributed architecture that tolerates node failures.", Topic: "工程与架构", Status: StatusMastered, Proficiency: 90},
			{Term: "idempotent", Phonetic: "/ˌaɪdemˈpoʊtənt/", PartOfSpeech: "adj.", Meaning: "幂等的（多次执行结果一致）", Example: "HTTP PUT and database migrations should be idempotent.", Topic: "技术专业词汇", Status: StatusMastered, Proficiency: 95},
			{Term: "bottleneck", Phonetic: "/ˈbɒtlnek/", PartOfSpeech: "n.", Meaning: "瓶颈，制约因素", Example: "Network latency became the primary bottleneck in the synchronization pipeline.", Topic: "工程与架构", Status: StatusMastered, Proficiency: 88},
			{Term: "mitigate", Phonetic: "/ˈmɪtɪɡeɪt/", PartOfSpeech: "v.", Meaning: "缓和，减轻（风险或损失）", Example: "Strict allowlists and timeouts mitigate SSRF security risks.", Topic: "职场与学术", Status: StatusFamiliar, Proficiency: 72},
			{Term: "ubiquitous", Phonetic: "/juːˈbɪkwɪtəs/", PartOfSpeech: "adj.", Meaning: "无处不在的，普遍存在的", Example: "Cloud-native microservices have become ubiquitous in modern enterprise systems.", Topic: "外刊与论文", Status: StatusLearning, Proficiency: 50},
			{Term: "trade-off", Phonetic: "/ˈtreɪd ɒf/", PartOfSpeech: "n.", Meaning: "权衡，取舍", Example: "Engineering design always involves a trade-off between consistency and latency.", Topic: "职场沟通", Status: StatusMastered, Proficiency: 92},
		},
		Grammar: []grammarPreset{
			{Category: "时态与语态", Title: "完成时态体系与被动语态在技术写作中的应用", Summary: "现在完成时强调对当前状态的影响；被动语态用于突出系统行为与客观实验结论。", ExampleNote: "The plugin signature has been verified before activation.", Difficulty: 2, MasteryScore: 85},
			{Category: "复合从句", Title: "定语从句与非限制性定语从句 (which / where / in which)", Summary: "在长难句和论文摘要中精准修饰先行词或整句结论。", ExampleNote: "The consensus protocol, which relies on lease locks, prevents duplicate execution.", Difficulty: 3, MasteryScore: 80},
			{Category: "非谓语动词", Title: "分词状语与独立主格结构", Summary: "使用现在分词/过去分词简化条件、伴随与原因状语从句，提高学术写作信息密度。", ExampleNote: "Given the memory constraints, the WASM runtime enforces a strict page limit.", Difficulty: 3, MasteryScore: 72},
			{Category: "虚拟与情态", Title: "虚拟语气与委婉商务/代码评审表达", Summary: "在跨文化沟通、架构评审与条件假设中准确表达推演与建议。", ExampleNote: "Had we not isolated the plugin runtime, a crash would have affected the host.", Difficulty: 4, MasteryScore: 68},
		},
	},
	"ru_foundation": {
		LanguageCode:    "ru",
		LanguageName:    "俄语 (Русский язык)",
		CurrentLevel:    "A1",
		TargetLevel:     "B1",
		BaseVocabSize:   200,
		TargetVocabSize: 2500,
		ListeningScore:  45,
		SpeakingScore:   40,
		ReadingScore:    55,
		WritingScore:    42,
		Vocab: []vocabPreset{
			{Term: "здравствуйте", Phonetic: "здра́вствуйте", PartOfSpeech: "межд.", Meaning: "您好（正式问候语，注意第一个 в 不发音）", Example: "Здравствуйте! Очень приятно познакомиться.", Topic: "日常礼仪", Status: StatusMastered, Proficiency: 90},
			{Term: "спасибо", Phonetic: "спаси́бо", PartOfSpeech: "частица", Meaning: "谢谢（非重读 о 弱化读如 а）", Example: "Большое спасибо за вашу помощь!", Topic: "日常礼仪", Status: StatusMastered, Proficiency: 95},
			{Term: "говорить", Phonetic: "говори́ть", PartOfSpeech: "гл. (II)", Meaning: "说，讲（未完成体，第二变位：я говорю, ты говоришь）", Example: "Я немного говорю по-русски и учу новые слова каждый день.", Topic: "核心动词", Status: StatusFamiliar, Proficiency: 70},
			{Term: "читать", Phonetic: "чита́ть", PartOfSpeech: "гл. (I)", Meaning: "阅读（未完成体，第一变位：я читаю, ты читаешь）", Example: "Вечером я люблю читать русские книги.", Topic: "核心动词", Status: StatusFamiliar, Proficiency: 75},
			{Term: "книга", Phonetic: "кни́га", PartOfSpeech: "сущ. (ж.р.)", Meaning: "书，书籍（阴性名词，四格 книгу，六格 о книге）", Example: "Эта книга очень интересная.", Topic: "学习与文化", Status: StatusMastered, Proficiency: 85},
			{Term: "алгоритм", Phonetic: "алгори́тм", PartOfSpeech: "сущ. (м.р.)", Meaning: "算法（阳性名词）", Example: "Этот алгоритм работает очень быстро и эффективно.", Topic: "科学与技术", Status: StatusLearning, Proficiency: 55},
			{Term: "понимать", Phonetic: "понима́ть", PartOfSpeech: "гл. (I)", Meaning: "理解，明白（未完成体：я понимаю, они понимают）", Example: "Теперь я хорошо понимаю русскую грамматику.", Topic: "核心动词", Status: StatusLearning, Proficiency: 50},
		},
		Grammar: []grammarPreset{
			{Category: "语音与文字", Title: "西里尔字母 (33个)、硬音与软音及元音弱化规则", Summary: "掌握硬辅音与软辅音配对、非重读元音 о/е/я 的弱化发音，以及浊辅音词尾清化。", ExampleNote: "молоко́ [мълако́]；год [гот]", Difficulty: 1, MasteryScore: 80},
			{Category: "名词与形容词性数", Title: "名词阳性、阴性、中性判断与复数构成", Summary: "辅音/й结尾多为阳性，-а/-я结尾为阴性，-о/-е结尾为中性；形容词词尾随名词性数一致变化。", ExampleNote: "новый дом (阳) / новая книга (阴) / новое окно (中)", Difficulty: 2, MasteryScore: 70},
			{Category: "名词六格 (Падежи)", Title: "第一格 (Именительный) 与第六格前置格 (Предложный)", Summary: "一格作主语；六格常与前置词 в / на / о 搭配表示地点（在…里/上）或谈论对象（词尾多变 -е / -ии）。", ExampleNote: "Я живу в Москве. Мы говорим о книге.", Difficulty: 2, MasteryScore: 65},
			{Category: "名词六格 (Падежи)", Title: "第四格宾格 (Винительный) 与直接宾语变化", Summary: "非动物阳性与中性名词四格同第一格；阴性 -а 变 -у、-я 变 -ю；动物阳性名词四格同第二格。", ExampleNote: "Я читаю интересную книгу. Я вижу брата.", Difficulty: 3, MasteryScore: 55},
			{Category: "名词六格 (Падежи)", Title: "第二格生格 (Родительный)、第三格与格 (Дательный) 与第五格工具格 (Творительный)", Summary: "二格表所属/否定没有 (у меня нет...)；三格表间接宾语/年龄；五格表使用的工具或与 с 搭配表伴随。", ExampleNote: "У меня нет времени (二格). Мне двадцать лет (三格). Писать ручкой (五格).", Difficulty: 4, MasteryScore: 40},
			{Category: "动词体系", Title: "动词第一变位 (-ать/-ять) 与第二变位 (-ить) 人称词尾", Summary: "按 я/ты/он/мы/вы/они 六个人称进行现在时与将来时词尾变位。", ExampleNote: "читать: читаю, читаешь, читают | говорить: говорю, говоришь, говорят", Difficulty: 3, MasteryScore: 60},
			{Category: "动词体系", Title: "动词未完成体 (НСВ) 与完成体 (СВ) 及运动动词 (идти / ходить)", Summary: "未完成体强调过程或重复动作，完成体强调结果与一次性完成；定向与不定向运动动词区分单向移动与往返习惯。", ExampleNote: "Я читал книгу два часа (过程) vs Я прочитал книгу (读完)；Я иду в школу.", Difficulty: 4, MasteryScore: 35},
		},
	},
}
