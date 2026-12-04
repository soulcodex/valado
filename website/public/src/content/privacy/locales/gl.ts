import type { PrivacyCopy } from '../types';
import { privacyOperator } from '../policy';

export const messages = {
  meta: {
    title: 'Privacidade · Valado',
    description:
      'Como se tratan os datos técnicos cando visitas a web e a documentación de Valado e como exercer os teus dereitos de protección de datos.',
    socialDescription:
      'Información sobre a privacidade na web e na documentación de Valado.',
  },
  title: 'Privacidade.',
  intro:
    'Este aviso abrangue a web e a documentación de Valado. Explica os datos técnicos relacionados coa visita, por que se tratan e os teus dereitos segundo o RXPD.',
  updated: 'Última revisión',
  back: 'Volver a Valado',
  sections: {
    operator: {
      title: 'Quen é o responsable',
      paragraphs: [
        `${privacyOperator.name} é o responsable do tratamento dos datos da web e da documentación de Valado. Valado é un proxecto de software gratuíto e sen fins comerciais.`,
        'Este aviso aplícase a valado.soulcodex.link e docs.valado.soulcodex.link. Se tes dúbidas sobre a privacidade ou queres exercer os teus dereitos, escribe ao enderezo de correo indicado a continuación.',
      ],
      links: [{ reference: 'contact', label: privacyOperator.email }],
    },
    data: {
      title: 'Datos relacionados coa túa visita',
      paragraphs: [
        'Cloudflare serve e protexe estas webs. Trata datos técnicos das peticións que poden incluír o teu enderezo IP, o URL solicitado, información do navegador e a hora da petición. Os diagnósticos de Workers tamén poden conter a localización aproximada e identificadores das peticións.',
        'O código da web non contén rastrexadores publicitarios, analítica do comportamento, rexistro de contas nin formularios de contacto. As fontes e os vídeos sérvense cos ficheiros da web.',
        'Mentres está activada a protección de Cloudflare Access, Cloudflare tamén trata o enderezo de correo co que accedes e as decisións de autenticación para restrinxir o acceso ás persoas autorizadas.',
      ],
    },
    purpose: {
      title: 'Por que se tratan estes datos',
      paragraphs: [
        'Os datos técnicos úsanse para servir páxinas e vídeos, manter a dispoñibilidade, investigar erros e protexer as webs fronte a usos abusivos.',
        'A base xurídica é o noso interese lexítimo en manter webs informativas seguras e fiables, segundo o artigo 6.1.f do RXPD.',
        'Se nos escribes, usamos o teu enderezo e a mensaxe para responder. A xestión das solicitudes de dereitos de protección de datos tamén cumpre as nosas obrigas legais segundo o artigo 6.1.c do RXPD.',
      ],
    },
    cookies: {
      title: 'Cookies e almacenamento no navegador',
      paragraphs: [
        'O código da nosa web non establece cookies de seguimento. Cloudflare pode usar cookies técnicas de seguridade para xestionar o tráfico automatizado ou rexistrar unha comprobación de seguridade superada. Cloudflare documenta as súas finalidades e duracións na súa referencia de cookies.',
        'Cando está activada a protección de Access, as cookies esenciais de autenticación e seguridade manteñen a túa sesión, incluída CF_Authorization. A súa duración depende da finalidade da cookie e da duración configurada para a sesión.',
      ],
      links: [
        {
          reference: 'cookies',
          label: 'Documentación de cookies de Cloudflare',
        },
        { reference: 'accessCookies', label: 'Cookies de Cloudflare Access' },
      ],
    },
    hosting: {
      title: 'Aloxamento e transferencias internacionais',
      paragraphs: [
        'Cloudflare proporciona aloxamento, distribución de contido, seguridade e reenvío de correo. As consultas de privacidade reenvíanse á caixa de correo existente do responsable. A rede global de Cloudflare pode tratar datos técnicos fóra do Espazo Económico Europeo.',
        'Cando Cloudflare trata datos persoais pola nosa conta, aplícase o seu acordo de tratamento de datos. Para as transferencias restrinxidas desde o EEE, ese acordo prevé garantías, incluídas as cláusulas contractuais tipo da UE. Podes ler as condicións e acceder ás cláusulas a través do acordo indicado a continuación.',
      ],
      links: [
        {
          reference: 'provider',
          label: 'Política de privacidade de Cloudflare',
        },
        {
          reference: 'transfers',
          label: 'Acordo de tratamento de datos de Cloudflare',
        },
      ],
    },
    retention: {
      title: 'Canto tempo se conservan os datos',
      paragraphs: [
        'Os límites documentados do servizo Workers de Cloudflare establecen a conservación dos rexistros operativos durante un máximo de sete días, segundo o plan, e das trazas durante sete días. Estes prazos refírense aos diagnósticos de Workers.',
        'O plan Zero Trust Free configurado conserva os rexistros de autenticación de Access durante un máximo de 24 horas. Son distintos dos diagnósticos de Workers.',
        'Cloudflare describe por separado o tratamento de datos da súa rede e dos seus servizos de seguridade e os criterios de conservación na súa política de privacidade. Dependen da finalidade do tratamento, dos riscos de seguridade e das obrigas legais aplicables.',
        'A correspondencia de privacidade consérvase mentres sexa necesaria para resolver unha solicitude e documentar a resposta, cumprir obrigas legais aplicables ou atender unha reclamación legal. Elimínase cando rematan esas finalidades.',
      ],
      links: [
        { reference: 'logs', label: 'Conservación dos rexistros de Workers' },
        { reference: 'traces', label: 'Conservación das trazas de Workers' },
        {
          reference: 'accessLogs',
          label: 'Conservación dos rexistros de Access',
        },
      ],
    },
    rights: {
      title: 'Os teus dereitos',
      paragraphs: [
        'Cando proceda, podes solicitar o acceso, a rectificación, a supresión ou a limitación do tratamento dos teus datos persoais e opoñerte ao tratamento baseado en intereses lexítimos. Usa o correo de privacidade indicado anteriormente. Podemos necesitar información limitada ao necesario para verificar a túa identidade e localizar os datos correspondentes.',
        'Tamén podes presentar unha reclamación ante unha autoridade de protección de datos, en particular no país da UE onde vivas ou traballes ou onde consideres que se produciu unha infracción. En España, a autoridade é a Agencia Española de Protección de Datos (AEPD).',
      ],
      links: [{ reference: 'authority', label: 'Os teus dereitos e a AEPD' }],
    },
  },
} satisfies PrivacyCopy;
