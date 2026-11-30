import type { PrivacyCopy } from '../types';
import { privacyOperator } from '../policy';

export const messages = {
  meta: {
    title: 'Privacidad · Valado',
    description:
      'Cómo se tratan los datos técnicos al visitar la web y la documentación de Valado, y cómo ejercer tus derechos de protección de datos.',
    socialDescription:
      'Información de privacidad de la web y la documentación de Valado.',
  },
  title: 'Privacidad.',
  intro:
    'Este aviso cubre la web y la documentación de Valado. Explica qué datos técnicos se tratan al visitarlas, con qué finalidad y cuáles son tus derechos según el RGPD.',
  updated: 'Última revisión',
  back: 'Volver a Valado',
  sections: {
    operator: {
      title: 'Quién es el responsable',
      paragraphs: [
        `${privacyOperator.name} es el responsable del tratamiento de los datos de la web y la documentación de Valado. Valado es un proyecto de software gratuito y sin actividad lucrativa.`,
        'Este aviso se aplica a valado.soulcodex.link y docs.valado.soulcodex.link. Para consultas de privacidad o para ejercer tus derechos, escribe al correo indicado a continuación.',
      ],
      links: [
        {
          reference: 'contact',
          label: privacyOperator.email,
        },
      ],
    },
    data: {
      title: 'Datos de tu visita',
      paragraphs: [
        'Cloudflare sirve y protege estas webs. Trata datos técnicos de las solicitudes, que pueden incluir tu dirección IP, la URL solicitada, información del navegador y la fecha y hora de la solicitud. Los registros de diagnóstico del Worker también pueden contener la ubicación aproximada e identificadores de la solicitud.',
        'El código de las webs no incluye rastreadores publicitarios, analítica de comportamiento, registro de cuentas ni formularios de contacto. Las fuentes y los vídeos se sirven con los archivos de la web.',
        'Mientras la protección de Cloudflare Access esté activada, Cloudflare también trata el correo de inicio de sesión y las decisiones de autenticación para limitar el acceso a las personas autorizadas.',
      ],
    },
    purpose: {
      title: 'Para qué se tratan estos datos',
      paragraphs: [
        'Los datos técnicos se utilizan para servir páginas y vídeos, mantener la disponibilidad, investigar errores y proteger las webs frente a usos abusivos.',
        'La base jurídica es nuestro interés legítimo en mantener webs informativas seguras y fiables, según el artículo 6.1.f del RGPD.',
        'Si nos escribes, utilizamos tu dirección y tu mensaje para responder. La gestión de solicitudes de derechos de protección de datos también permite cumplir nuestras obligaciones legales, según el artículo 6.1.c del RGPD.',
      ],
    },
    cookies: {
      title: 'Cookies y almacenamiento del navegador',
      paragraphs: [
        'El código de nuestras webs no instala cookies de seguimiento. Cloudflare puede utilizar cookies técnicas de seguridad para gestionar el tráfico automatizado o recordar una comprobación de seguridad superada. Su documentación de cookies explica las finalidades y la duración de cada una.',
        'Cuando la protección de Access está activada, las cookies esenciales de autenticación y seguridad mantienen la sesión iniciada, incluida CF_Authorization. Su duración depende de la finalidad de cada cookie y del tiempo de sesión configurado.',
      ],
      links: [
        {
          reference: 'cookies',
          label: 'Documentación de cookies de Cloudflare',
        },
        {
          reference: 'accessCookies',
          label: 'Cookies de Cloudflare Access',
        },
      ],
    },
    hosting: {
      title: 'Alojamiento y transferencias internacionales',
      paragraphs: [
        'Cloudflare proporciona el alojamiento, la distribución de contenido, la seguridad y el reenvío de correo. Las consultas de privacidad se reenvían al buzón habitual del responsable. La red global de Cloudflare puede tratar datos técnicos fuera del Espacio Económico Europeo.',
        'Cuando Cloudflare trata datos personales por nuestra cuenta, se aplica su acuerdo de tratamiento de datos. Para las transferencias desde el EEE que requieran garantías, este acuerdo prevé, entre otras medidas, las cláusulas contractuales tipo de la UE. Puedes consultar esas condiciones y acceder a las cláusulas mediante el acuerdo enlazado a continuación.',
      ],
      links: [
        {
          reference: 'provider',
          label: 'Política de privacidad de Cloudflare',
        },
        {
          reference: 'transfers',
          label: 'Acuerdo de tratamiento de datos de Cloudflare',
        },
      ],
    },
    retention: {
      title: 'Cuánto tiempo se conservan',
      paragraphs: [
        'Los límites documentados del servicio Workers de Cloudflare establecen un máximo de siete días para los registros operativos, según el plan, y siete días para las trazas. Estos plazos corresponden al diagnóstico de Workers.',
        'El plan Zero Trust Free configurado conserva los registros de autenticación de Access durante un máximo de 24 horas. Son registros distintos de los de diagnóstico de Workers.',
        'Cloudflare describe por separado sus tratamientos de red y seguridad y los criterios de conservación en su política de privacidad. Estos dependen de la finalidad, los riesgos de seguridad y las obligaciones legales aplicables.',
        'Las consultas de privacidad se conservan mientras sean necesarias para resolver la solicitud y dejar constancia de la respuesta, o para cumplir obligaciones legales aplicables o atender una reclamación. Se eliminan cuando terminan esas finalidades.',
      ],
      links: [
        {
          reference: 'logs',
          label: 'Conservación de registros de Workers',
        },
        {
          reference: 'traces',
          label: 'Conservación de trazas de Workers',
        },
        {
          reference: 'accessLogs',
          label: 'Conservación de registros de Access',
        },
      ],
    },
    rights: {
      title: 'Tus derechos',
      paragraphs: [
        'Cuando corresponda, puedes solicitar el acceso, la rectificación, la supresión o la limitación del tratamiento de tus datos, y oponerte al tratamiento basado en intereses legítimos. Utiliza el correo de privacidad indicado arriba. Podemos pedir la información necesaria para verificar tu identidad y localizar los datos afectados.',
        'También puedes presentar una reclamación ante una autoridad de protección de datos, en particular en el país de la UE donde vivas o trabajes, o donde consideres que se ha producido una infracción. En España, la autoridad es la Agencia Española de Protección de Datos (AEPD).',
      ],
      links: [
        {
          reference: 'authority',
          label: 'Tus derechos y la AEPD',
        },
      ],
    },
  },
} satisfies PrivacyCopy;
