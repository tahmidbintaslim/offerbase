package review

import "strings"

// skillVocab is the curated list of terms the ATS keyword check looks for. One term per line:
// "canonical | alias | alias". Terms are lowercase and may be multi-word; matching is on whole words
// (see terms). Common English words that are also tech names ("go", "c", "r") are left out or guarded,
// so a posting's "go above and beyond" doesn't become a keyword.
// shortcut: hand-curated English list; grow it (or load it from a file) when users report missing terms.
const skillVocab = `
javascript | js | ecmascript | es6
typescript
python | python3
java
go | golang
rust
c++ | cpp
c# | csharp
.net | dotnet | .net core | asp.net
ruby
ruby on rails | rails | ror
php
laravel
kotlin
swift
objective-c
scala
elixir
erlang
haskell
clojure
perl
lua
dart
flutter
matlab
sas
stata
bash | shell scripting
powershell
sql
nosql
graphql
html | html5
css | css3
sass | scss
tailwind | tailwind css | tailwindcss
react | react.js | reactjs
react native
next.js | nextjs
vue | vue.js | vuejs
nuxt | nuxt.js
angular | angularjs
svelte
redux
jquery
node.js | nodejs
express.js | expressjs
nestjs | nest.js
deno
django
flask
fastapi
spring boot | springboot | spring framework
hibernate
rest api | rest apis | restful | restful api | restful apis
grpc
websockets | websocket
microservices | microservice
serverless
postgresql | postgres | psql
mysql
mariadb
sqlite
oracle
sql server | mssql | microsoft sql server
mongodb | mongo
redis
cassandra
dynamodb
elasticsearch | elastic search | opensearch
kafka | apache kafka
rabbitmq
snowflake
bigquery
redshift
databricks
spark | apache spark | pyspark
hadoop
airflow | apache airflow
dbt
etl | elt
data pipelines | data pipeline
data warehouse | data warehousing
data modeling | data modelling
data engineering
data analysis | data analytics
data science
data visualization | data visualisation
machine learning | ml
deep learning
artificial intelligence | ai
natural language processing | nlp
computer vision
large language models | llm | llms
generative ai | genai
pytorch
tensorflow
keras
scikit-learn | sklearn
pandas
numpy
jupyter
statistics | statistical analysis
a/b testing | ab testing | experimentation
tableau
power bi | powerbi
looker
excel | microsoft excel
google analytics
aws | amazon web services
azure | microsoft azure
gcp | google cloud | google cloud platform
cloudflare
heroku
vercel
docker | containers
kubernetes | k8s
helm
terraform
ansible
pulumi
cloudformation
ci/cd | ci cd | continuous integration | continuous delivery | continuous deployment
jenkins
github actions
gitlab ci | gitlab
circleci
git
github
linux | unix
nginx
devops
site reliability engineering | sre
observability
monitoring
prometheus
grafana
datadog
splunk
infrastructure as code | iac
distributed systems
system design
scalability
high availability
performance optimization | performance tuning
caching
concurrency
algorithms
data structures
object-oriented programming | oop | object oriented
functional programming
design patterns
test-driven development | tdd
unit testing | unit tests
integration testing | integration tests
end-to-end testing | e2e testing | e2e tests
automated testing | test automation
qa | quality assurance
selenium
cypress
playwright
jest
junit
pytest
security | cybersecurity | information security | infosec
application security | appsec
penetration testing | pentesting
owasp
iam | identity and access management
oauth | oauth2 | oauth 2.0
sso | single sign-on
encryption
gdpr
soc 2 | soc2
hipaa
pci dss | pci
compliance
networking
tcp/ip
dns
api design
apis | api
sdk | sdks
mobile development
ios
android
web development
frontend | front-end | front end
backend | back-end | back end
full stack | full-stack | fullstack
embedded systems | embedded
firmware
blockchain
web3
game development
unity
unreal engine
figma
adobe xd
adobe creative suite | adobe creative cloud
photoshop
illustrator
indesign
after effects
ui design | user interface design
ux design | user experience design | user experience
ui/ux | ux/ui
interaction design
visual design
product design
graphic design
design systems | design system
prototyping
wireframing | wireframes
user research | ux research
usability testing
accessibility | a11y | wcag
information architecture
typography
motion design
product management
product strategy
product roadmap | roadmap | roadmaps | roadmapping
product discovery
product analytics
product-led growth | plg
go-to-market | gtm
user stories
requirements gathering
stakeholder management | stakeholders
okrs | okr
kpis | kpi
metrics
agile
scrum
kanban
jira
confluence
six sigma
project management
program management
pmp
prince2
change management
risk management
budgeting | budget management
forecasting
financial modeling | financial modelling
financial analysis
accounting
bookkeeping
gaap
ifrs
fp&a
quickbooks
sap
erp
salesforce
crm
hubspot
marketo
seo | search engine optimization
sem | search engine marketing
ppc
content marketing
digital marketing
email marketing
social media marketing | social media
growth marketing
performance marketing
marketing automation
brand strategy | branding
copywriting
public relations
market research
competitive analysis
customer success
customer support | customer service
account management
business development
sales
b2b
b2c
saas
lead generation
negotiation
partnerships
e-commerce | ecommerce
supply chain
logistics
procurement
operations
business analysis
business intelligence | bi
process improvement
strategic planning
leadership
team leadership | team lead
people management
mentoring | mentorship | coaching
hiring | recruiting | recruitment
cross-functional collaboration | cross-functional
communication | communication skills
presentation skills | presentations
problem solving | problem-solving
critical thinking
attention to detail
time management
technical writing | documentation
open source
software engineering
software development
software architecture
cloud computing | cloud
cloud architecture
solutions architecture
mlops
llmops
prompt engineering
retrieval-augmented generation | rag
vector databases | vector database
pgvector
langchain
hugging face | huggingface
openai
openapi | swagger
json
xml
yaml
protobuf | protocol buffers
webassembly | wasm
webpack
vite
babel
npm
yarn
storybook
chrome extensions | browser extensions
incident management | incident response
on-call
troubleshooting
debugging
code review | code reviews
pair programming
mobile app | mobile apps
react query | tanstack query
zod
stripe
twilio
shopify
wordpress
`

// vocab maps every spelling (canonical or alias, lowercase, single-space separated words) to its canonical term.
var vocab = map[string]string{}

// vocabWords holds every word used in vocab, so tokens like "ci/cd" or "front-end" are kept whole.
var vocabWords = map[string]bool{}

// maxPhraseWords is the longest entry in vocab, in words.
var maxPhraseWords int

func init() {
	for _, line := range strings.Split(skillVocab, "\n") {
		parts := strings.Split(line, "|")
		canon := strings.Join(strings.Fields(parts[0]), " ")
		if canon == "" {
			continue
		}
		for _, p := range parts {
			k := strings.Fields(p)
			for _, w := range k {
				vocabWords[w] = true
			}
			vocab[strings.Join(k, " ")] = canon
			maxPhraseWords = max(maxPhraseWords, len(k))
		}
	}
}

// actionVerbs open strong resume bullets (past and present tense).
var actionVerbs = map[string]bool{}

func init() {
	for _, v := range strings.Fields(`accelerated achieved acquired adapted added addressed administered advised
		analyzed analysed architected assembled assessed audited authored automated balanced boosted briefed built
		calculated captured championed clarified coached collaborated combined completed composed conceived conducted
		configured consolidated constructed consulted contributed controlled converted coordinated created cultivated
		cut debugged decreased defined delivered deployed designed developed devised diagnosed directed discovered
		doubled drafted drove earned edited eliminated enabled engineered enhanced established evaluated executed
		expanded expedited facilitated forecasted formulated founded generated grew guided halved handled headed
		hired identified implemented improved increased influenced initiated innovated inspected installed instituted
		integrated introduced invented investigated launched led leveraged maintained managed mapped maximized
		mentored merged migrated minimized modeled modelled modernized monitored motivated negotiated optimized
		orchestrated organized organised originated outperformed overhauled oversaw partnered performed piloted
		pioneered planned prepared presented prioritized produced programmed promoted proposed prototyped provided
		published raised rebuilt recruited redesigned reduced refactored refined reengineered reorganized replaced
		reported researched resolved restructured revamped reviewed revitalized saved scaled scheduled secured
		shipped simplified slashed solved spearheaded standardized streamlined strengthened structured supervised
		surpassed synthesized tested trained transformed tripled troubleshot unified upgraded validated wrote
		accelerate achieve analyze architect automate build coach collaborate create cut debug decrease define
		deliver deploy design develop drive engineer establish expand grow implement improve increase launch lead
		maintain manage mentor migrate optimize own plan reduce refactor scale ship streamline test train write`) {
		actionVerbs[v] = true
	}
}
