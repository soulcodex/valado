import type { PrivacyCopy } from '../types';
import { privacyOperator } from '../policy';

export const messages = {
  meta: {
    title: 'Privacy · Valado',
    description:
      'How technical data is processed when you visit the Valado website and documentation, and how to exercise your privacy rights.',
    socialDescription:
      'Privacy information for the Valado website and documentation.',
  },
  title: 'Privacy.',
  intro:
    'This notice covers the Valado website and documentation. It explains the technical data involved in visiting them, why it is processed and your rights under the GDPR.',
  updated: 'Last revised',
  back: 'Back to Valado',
  sections: {
    operator: {
      title: 'Who is responsible',
      paragraphs: [
        `${privacyOperator.name} is the data controller for the Valado website and documentation. Valado is a free, non-commercial software project.`,
        'This notice applies to valado.soulcodex.link and docs.valado.soulcodex.link. For privacy questions or to exercise your rights, email the address below.',
      ],
      links: [
        {
          reference: 'contact',
          label: privacyOperator.email,
        },
      ],
    },
    data: {
      title: 'Data involved in your visit',
      paragraphs: [
        'Cloudflare delivers and protects these websites. It processes technical request data, which can include your IP address, requested URL, browser information and request time. Worker diagnostics can also contain approximate location and request identifiers.',
        'The website code contains no advertising trackers, behavioural analytics, account registration or contact forms. Fonts and videos are served with the website files.',
        'While Cloudflare Access protection is enabled, Cloudflare also processes your sign-in email address and authentication decisions to restrict access to authorised visitors.',
      ],
    },
    purpose: {
      title: 'Why this data is processed',
      paragraphs: [
        'Technical data is used to deliver pages and videos, maintain availability, investigate errors and protect the websites against abuse.',
        'The legal basis is our legitimate interest in operating secure, reliable informational websites, under Article 6(1)(f) GDPR.',
        'If you email us, we use your address and message to respond. Handling data-protection rights requests also fulfils our legal obligations under Article 6(1)(c) GDPR.',
      ],
    },
    cookies: {
      title: 'Cookies and browser storage',
      paragraphs: [
        'Our website code does not set tracking cookies. Cloudflare may use technical security cookies to manage automated traffic or record a successful security check. Cloudflare documents their purposes and lifetimes in its cookie reference.',
        'When Access protection is enabled, essential authentication and security cookies maintain your sign-in session, including CF_Authorization. Their lifetimes depend on the cookie purpose and configured session duration.',
      ],
      links: [
        {
          reference: 'cookies',
          label: 'Cloudflare’s cookie documentation',
        },
        {
          reference: 'accessCookies',
          label: 'Cloudflare Access cookies',
        },
      ],
    },
    hosting: {
      title: 'Hosting and international transfers',
      paragraphs: [
        'Cloudflare provides hosting, content delivery, security and email forwarding. Privacy enquiries are forwarded to the operator’s existing mailbox. Cloudflare’s global network may process technical data outside the European Economic Area.',
        'When Cloudflare processes personal data on our behalf, its Data Processing Addendum applies. For restricted transfers from the EEA, that agreement provides safeguards including the EU Standard Contractual Clauses. You can read those terms and access the clauses through the agreement below.',
      ],
      links: [
        {
          reference: 'provider',
          label: 'Cloudflare privacy policy',
        },
        {
          reference: 'transfers',
          label: 'Cloudflare Data Processing Addendum',
        },
      ],
    },
    retention: {
      title: 'How long data is kept',
      paragraphs: [
        'Cloudflare’s documented Workers service limits retain operational logs for up to seven days, depending on the plan, and traces for seven days. These periods concern Worker diagnostics.',
        'The configured Zero Trust Free plan retains Access authentication logs for up to 24 hours. These are separate from Worker diagnostics.',
        'Cloudflare separately describes its network and security processing and retention criteria in its privacy policy. They depend on the processing purpose, security risks and applicable legal obligations.',
        'Privacy correspondence is kept while needed to resolve a request and document the response, or to meet applicable legal obligations or handle a legal claim. It is deleted when those purposes end.',
      ],
      links: [
        {
          reference: 'logs',
          label: 'Workers log retention',
        },
        {
          reference: 'traces',
          label: 'Workers trace retention',
        },
        {
          reference: 'accessLogs',
          label: 'Access log retention',
        },
      ],
    },
    rights: {
      title: 'Your rights',
      paragraphs: [
        'Where applicable, you can request access, correction, erasure or restriction of your personal data, and object to processing based on legitimate interests. Use the privacy email above. We may need proportionate information to verify your identity and locate the data concerned.',
        'You can also lodge a complaint with a data protection authority, particularly in the EU country where you live or work, or where you believe an infringement occurred. In Spain, the authority is the Agencia Española de Protección de Datos (AEPD).',
      ],
      links: [
        {
          reference: 'authority',
          label: 'Your rights and the AEPD',
        },
      ],
    },
  },
} satisfies PrivacyCopy;
