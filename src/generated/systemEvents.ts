// Code generated from the System event TypeSpec contract. DO NOT EDIT.
import type { SystemEventAction } from './site-orval/models.ts'

export const systemEventCatalogue = {
  "onsite_form.shown": {
    "group": "website",
    "identity": "optional",
    "erasure": "delete",
    "anonymousProperties": [],
    "filterKeys": [
      "formId",
      "versionId"
    ],
    "uses": {
      "history": true,
      "count": true,
      "rule": false,
      "start": false,
      "exit": false,
      "goal": false,
      "wait": false,
      "webhook": true,
      "result": false
    },
    "filterKinds": {
      "formId": "string",
      "versionId": "string"
    }
  },
  "onsite_form.closed": {
    "group": "website",
    "identity": "optional",
    "erasure": "delete",
    "anonymousProperties": [],
    "filterKeys": [
      "formId",
      "versionId"
    ],
    "uses": {
      "history": true,
      "count": true,
      "rule": false,
      "start": false,
      "exit": false,
      "goal": false,
      "wait": false,
      "webhook": true,
      "result": false
    },
    "filterKinds": {
      "formId": "string",
      "versionId": "string"
    }
  },
  "onsite_form.clicked": {
    "group": "website",
    "identity": "optional",
    "erasure": "delete",
    "anonymousProperties": [],
    "filterKeys": [
      "formId",
      "versionId"
    ],
    "uses": {
      "history": true,
      "count": true,
      "rule": true,
      "start": true,
      "exit": true,
      "goal": true,
      "wait": true,
      "webhook": true,
      "result": true
    },
    "filterKinds": {
      "formId": "string",
      "versionId": "string"
    }
  },
  "onsite_form.submitted": {
    "group": "website",
    "identity": "optional",
    "erasure": "delete",
    "anonymousProperties": [],
    "filterKeys": [
      "formId",
      "versionId"
    ],
    "uses": {
      "history": true,
      "count": true,
      "rule": true,
      "start": true,
      "exit": true,
      "goal": true,
      "wait": true,
      "webhook": true,
      "result": true
    },
    "filterKinds": {
      "formId": "string",
      "versionId": "string"
    }
  },
  "visit.started": {
    "group": "website",
    "identity": "optional",
    "erasure": "delete",
    "anonymousProperties": [],
    "filterKeys": [
      "url",
      "referrer",
      "utm_source",
      "utm_medium",
      "utm_campaign",
      "utm_term",
      "utm_content",
      "utm_id"
    ],
    "uses": {
      "history": true,
      "count": true,
      "rule": false,
      "start": false,
      "exit": false,
      "goal": false,
      "wait": false,
      "webhook": true,
      "result": false
    },
    "filterKinds": {
      "url": "string",
      "referrer": "string",
      "utm_source": "string",
      "utm_medium": "string",
      "utm_campaign": "string",
      "utm_term": "string",
      "utm_content": "string",
      "utm_id": "string"
    }
  },
  "contact.created": {
    "group": "contact",
    "identity": "linked",
    "erasure": "anonymize",
    "anonymousProperties": [],
    "filterKeys": [
      "createdVia"
    ],
    "uses": {
      "history": true,
      "count": true,
      "rule": true,
      "start": true,
      "exit": true,
      "goal": true,
      "wait": true,
      "webhook": true,
      "result": true
    },
    "filterKinds": {
      "createdVia": "string"
    }
  },
  "contact.merged": {
    "group": "contact",
    "identity": "linked",
    "erasure": "anonymize",
    "anonymousProperties": [],
    "filterKeys": [],
    "uses": {
      "history": true,
      "count": false,
      "rule": false,
      "start": false,
      "exit": false,
      "goal": false,
      "wait": false,
      "webhook": true,
      "result": false
    },
    "filterKinds": {}
  },
  "contact.erased": {
    "group": "contact",
    "identity": "anonymous",
    "erasure": "accountability",
    "anonymousProperties": [],
    "filterKeys": [],
    "uses": {
      "history": true,
      "count": false,
      "rule": false,
      "start": false,
      "exit": false,
      "goal": false,
      "wait": false,
      "webhook": true,
      "result": false
    },
    "filterKinds": {}
  },
  "message.clicked": {
    "group": "message",
    "identity": "optional",
    "erasure": "anonymize",
    "anonymousProperties": [
      "channel",
      "machine",
      "sendingDomain",
      "surface"
    ],
    "filterKeys": [
      "url",
      "automationStepId",
      "surface",
      "integrationId"
    ],
    "channelUses": [
      {
        "channel": "email",
        "uses": {
          "history": true,
          "count": true,
          "rule": true,
          "start": true,
          "exit": true,
          "goal": true,
          "wait": true,
          "webhook": true,
          "result": false
        }
      },
      {
        "channel": "sms",
        "uses": {
          "history": true,
          "count": true,
          "rule": true,
          "start": true,
          "exit": true,
          "goal": true,
          "wait": true,
          "webhook": true,
          "result": false
        }
      },
      {
        "channel": "telegram",
        "uses": {
          "history": true,
          "count": true,
          "rule": true,
          "start": true,
          "exit": true,
          "goal": true,
          "wait": true,
          "webhook": true,
          "result": false
        }
      },
      {
        "channel": "whatsapp",
        "uses": {
          "history": true,
          "count": true,
          "rule": true,
          "start": true,
          "exit": true,
          "goal": true,
          "wait": true,
          "webhook": true,
          "result": false
        }
      }
    ],
    "filterKinds": {
      "url": "string",
      "automationStepId": "string",
      "surface": "string",
      "integrationId": "integer"
    },
    "filterChannels": {
      "integrationId": [
        "sms",
        "telegram",
        "whatsapp"
      ]
    }
  },
  "message.sent": {
    "group": "message",
    "identity": "optional",
    "erasure": "anonymize",
    "anonymousProperties": [
      "channel",
      "surface",
      "reason",
      "sendingDomain",
      "captured"
    ],
    "filterKeys": [
      "surface"
    ],
    "channelUses": [
      {
        "channel": "email",
        "uses": {
          "history": true,
          "count": true,
          "rule": false,
          "start": false,
          "exit": false,
          "goal": false,
          "wait": false,
          "webhook": true,
          "result": false
        }
      },
      {
        "channel": "sms",
        "uses": {
          "history": true,
          "count": true,
          "rule": false,
          "start": false,
          "exit": false,
          "goal": false,
          "wait": false,
          "webhook": true,
          "result": false
        }
      },
      {
        "channel": "telegram",
        "uses": {
          "history": true,
          "count": true,
          "rule": false,
          "start": false,
          "exit": false,
          "goal": false,
          "wait": false,
          "webhook": true,
          "result": false
        }
      },
      {
        "channel": "whatsapp",
        "uses": {
          "history": true,
          "count": true,
          "rule": false,
          "start": false,
          "exit": false,
          "goal": false,
          "wait": false,
          "webhook": true,
          "result": false
        }
      }
    ],
    "filterKinds": {
      "surface": "string"
    }
  },
  "message.skipped": {
    "group": "message",
    "identity": "optional",
    "erasure": "anonymize",
    "anonymousProperties": [
      "channel",
      "surface",
      "reason",
      "sendingDomain",
      "captured"
    ],
    "filterKeys": [
      "surface"
    ],
    "channelUses": [
      {
        "channel": "email",
        "uses": {
          "history": true,
          "count": true,
          "rule": false,
          "start": false,
          "exit": false,
          "goal": false,
          "wait": false,
          "webhook": true,
          "result": false
        }
      },
      {
        "channel": "sms",
        "uses": {
          "history": true,
          "count": true,
          "rule": false,
          "start": false,
          "exit": false,
          "goal": false,
          "wait": false,
          "webhook": true,
          "result": false
        }
      },
      {
        "channel": "telegram",
        "uses": {
          "history": true,
          "count": true,
          "rule": false,
          "start": false,
          "exit": false,
          "goal": false,
          "wait": false,
          "webhook": true,
          "result": false
        }
      },
      {
        "channel": "whatsapp",
        "uses": {
          "history": true,
          "count": true,
          "rule": false,
          "start": false,
          "exit": false,
          "goal": false,
          "wait": false,
          "webhook": true,
          "result": false
        }
      }
    ],
    "filterKinds": {
      "surface": "string"
    }
  },
  "message.failed": {
    "group": "message",
    "identity": "optional",
    "erasure": "anonymize",
    "anonymousProperties": [
      "channel",
      "surface",
      "reason",
      "sendingDomain",
      "captured"
    ],
    "filterKeys": [
      "surface"
    ],
    "channelUses": [
      {
        "channel": "email",
        "uses": {
          "history": true,
          "count": true,
          "rule": false,
          "start": false,
          "exit": false,
          "goal": false,
          "wait": false,
          "webhook": true,
          "result": false
        }
      },
      {
        "channel": "sms",
        "uses": {
          "history": true,
          "count": true,
          "rule": false,
          "start": false,
          "exit": false,
          "goal": false,
          "wait": false,
          "webhook": true,
          "result": false
        }
      },
      {
        "channel": "telegram",
        "uses": {
          "history": true,
          "count": true,
          "rule": false,
          "start": false,
          "exit": false,
          "goal": false,
          "wait": false,
          "webhook": true,
          "result": false
        }
      },
      {
        "channel": "whatsapp",
        "uses": {
          "history": true,
          "count": true,
          "rule": false,
          "start": false,
          "exit": false,
          "goal": false,
          "wait": false,
          "webhook": true,
          "result": false
        }
      }
    ],
    "filterKinds": {
      "surface": "string"
    }
  },
  "message.unconfirmed": {
    "group": "message",
    "identity": "optional",
    "erasure": "anonymize",
    "anonymousProperties": [
      "channel",
      "surface",
      "reason",
      "sendingDomain",
      "captured"
    ],
    "filterKeys": [
      "surface"
    ],
    "channelUses": [
      {
        "channel": "email",
        "uses": {
          "history": true,
          "count": true,
          "rule": false,
          "start": false,
          "exit": false,
          "goal": false,
          "wait": false,
          "webhook": true,
          "result": false
        }
      },
      {
        "channel": "sms",
        "uses": {
          "history": true,
          "count": true,
          "rule": false,
          "start": false,
          "exit": false,
          "goal": false,
          "wait": false,
          "webhook": true,
          "result": false
        }
      },
      {
        "channel": "telegram",
        "uses": {
          "history": true,
          "count": true,
          "rule": false,
          "start": false,
          "exit": false,
          "goal": false,
          "wait": false,
          "webhook": true,
          "result": false
        }
      },
      {
        "channel": "whatsapp",
        "uses": {
          "history": true,
          "count": true,
          "rule": false,
          "start": false,
          "exit": false,
          "goal": false,
          "wait": false,
          "webhook": true,
          "result": false
        }
      }
    ],
    "filterKinds": {
      "surface": "string"
    }
  },
  "message.delivered": {
    "group": "message",
    "identity": "optional",
    "erasure": "anonymize",
    "anonymousProperties": [
      "channel",
      "sendingDomain",
      "surface"
    ],
    "filterKeys": [
      "integrationId"
    ],
    "channelUses": [
      {
        "channel": "email",
        "uses": {
          "history": true,
          "count": true,
          "rule": false,
          "start": false,
          "exit": false,
          "goal": false,
          "wait": false,
          "webhook": true,
          "result": false
        }
      },
      {
        "channel": "sms",
        "uses": {
          "history": true,
          "count": true,
          "rule": true,
          "start": true,
          "exit": true,
          "goal": true,
          "wait": true,
          "webhook": true,
          "result": false
        }
      },
      {
        "channel": "whatsapp",
        "uses": {
          "history": true,
          "count": true,
          "rule": true,
          "start": true,
          "exit": true,
          "goal": true,
          "wait": true,
          "webhook": true,
          "result": false
        }
      }
    ],
    "filterKinds": {
      "integrationId": "integer"
    },
    "filterChannels": {
      "integrationId": [
        "sms",
        "whatsapp"
      ]
    }
  },
  "email.delayed": {
    "group": "email",
    "identity": "optional",
    "erasure": "anonymize",
    "anonymousProperties": [
      "sendingDomain",
      "bounceKind"
    ],
    "filterKeys": [],
    "channelUses": [
      {
        "channel": "email",
        "uses": {
          "history": true,
          "count": true,
          "rule": false,
          "start": false,
          "exit": false,
          "goal": false,
          "wait": false,
          "webhook": true,
          "result": false
        }
      }
    ],
    "filterKinds": {}
  },
  "email.dropped": {
    "group": "email",
    "identity": "optional",
    "erasure": "anonymize",
    "anonymousProperties": [
      "sendingDomain",
      "bounceKind"
    ],
    "filterKeys": [],
    "channelUses": [
      {
        "channel": "email",
        "uses": {
          "history": true,
          "count": true,
          "rule": false,
          "start": false,
          "exit": false,
          "goal": false,
          "wait": false,
          "webhook": true,
          "result": false
        }
      }
    ],
    "filterKinds": {}
  },
  "email.opened": {
    "group": "email",
    "identity": "optional",
    "erasure": "anonymize",
    "anonymousProperties": [
      "sendingDomain"
    ],
    "filterKeys": [
      "url",
      "via",
      "automationStepId"
    ],
    "channelUses": [
      {
        "channel": "email",
        "uses": {
          "history": true,
          "count": true,
          "rule": true,
          "start": true,
          "exit": true,
          "goal": true,
          "wait": true,
          "webhook": true,
          "result": false
        }
      }
    ],
    "filterKinds": {
      "url": "string",
      "via": "string",
      "automationStepId": "string"
    }
  },
  "email.unsubscribed": {
    "group": "email",
    "identity": "optional",
    "erasure": "anonymize",
    "anonymousProperties": [],
    "filterKeys": [
      "scope",
      "topicId",
      "via"
    ],
    "channelUses": [
      {
        "channel": "email",
        "uses": {
          "history": true,
          "count": true,
          "rule": true,
          "start": true,
          "exit": true,
          "goal": true,
          "wait": true,
          "webhook": true,
          "result": false
        }
      }
    ],
    "filterKinds": {
      "scope": "string",
      "topicId": "integer",
      "via": "string"
    }
  },
  "email.bounced": {
    "group": "email",
    "identity": "optional",
    "erasure": "anonymize",
    "anonymousProperties": [
      "sendingDomain",
      "bounceKind"
    ],
    "filterKeys": [],
    "channelUses": [
      {
        "channel": "email",
        "uses": {
          "history": true,
          "count": true,
          "rule": false,
          "start": false,
          "exit": false,
          "goal": false,
          "wait": false,
          "webhook": true,
          "result": false
        }
      }
    ],
    "filterKinds": {}
  },
  "email.complained": {
    "group": "email",
    "identity": "optional",
    "erasure": "anonymize",
    "anonymousProperties": [
      "sendingDomain",
      "bounceKind"
    ],
    "filterKeys": [],
    "channelUses": [
      {
        "channel": "email",
        "uses": {
          "history": true,
          "count": true,
          "rule": false,
          "start": false,
          "exit": false,
          "goal": false,
          "wait": false,
          "webhook": true,
          "result": false
        }
      }
    ],
    "filterKinds": {}
  },
  "email.confirmed": {
    "group": "contact",
    "identity": "linked",
    "erasure": "delete",
    "anonymousProperties": [],
    "filterKeys": [
      "provenance",
      "via"
    ],
    "channelUses": [
      {
        "channel": "email",
        "uses": {
          "history": true,
          "count": true,
          "rule": true,
          "start": true,
          "exit": true,
          "goal": true,
          "wait": true,
          "webhook": true,
          "result": true
        }
      }
    ],
    "filterKinds": {
      "provenance": "string",
      "via": "string"
    }
  },
  "email.verified": {
    "group": "contact",
    "identity": "linked",
    "erasure": "delete",
    "anonymousProperties": [],
    "filterKeys": [
      "via"
    ],
    "channelUses": [
      {
        "channel": "email",
        "uses": {
          "history": true,
          "count": true,
          "rule": true,
          "start": true,
          "exit": true,
          "goal": true,
          "wait": true,
          "webhook": true,
          "result": true
        }
      }
    ],
    "filterKinds": {
      "via": "string"
    }
  },
  "contact.tagged": {
    "group": "contact",
    "identity": "linked",
    "erasure": "delete",
    "anonymousProperties": [],
    "filterKeys": [
      "tag"
    ],
    "uses": {
      "history": true,
      "count": true,
      "rule": true,
      "start": true,
      "exit": true,
      "goal": true,
      "wait": true,
      "webhook": true,
      "result": true
    },
    "filterKinds": {
      "tag": "string"
    }
  },
  "contact.untagged": {
    "group": "contact",
    "identity": "linked",
    "erasure": "delete",
    "anonymousProperties": [],
    "filterKeys": [
      "tag"
    ],
    "uses": {
      "history": true,
      "count": true,
      "rule": true,
      "start": true,
      "exit": true,
      "goal": true,
      "wait": true,
      "webhook": true,
      "result": true
    },
    "filterKinds": {
      "tag": "string"
    }
  },
  "contact.field_changed": {
    "group": "contact",
    "identity": "linked",
    "erasure": "delete",
    "anonymousProperties": [],
    "filterKeys": [
      "fieldKind",
      "coreField",
      "customFieldKey",
      "operation",
      "newValue"
    ],
    "uses": {
      "history": true,
      "count": true,
      "rule": true,
      "start": true,
      "exit": true,
      "goal": true,
      "wait": true,
      "webhook": true,
      "result": true
    },
    "filterKinds": {
      "fieldKind": "string",
      "coreField": "string",
      "customFieldKey": "string",
      "operation": "string",
      "newValue": "boolean|number|string"
    }
  },
  "automation.enrolled": {
    "group": "automation",
    "identity": "linked",
    "erasure": "delete",
    "anonymousProperties": [],
    "filterKeys": [
      "automationId"
    ],
    "uses": {
      "history": true,
      "count": true,
      "rule": true,
      "start": true,
      "exit": true,
      "goal": true,
      "wait": true,
      "webhook": true,
      "result": true
    },
    "filterKinds": {
      "automationId": "integer"
    }
  },
  "automation.completed": {
    "group": "automation",
    "identity": "linked",
    "erasure": "delete",
    "anonymousProperties": [],
    "filterKeys": [
      "automationId"
    ],
    "uses": {
      "history": true,
      "count": true,
      "rule": true,
      "start": true,
      "exit": true,
      "goal": true,
      "wait": true,
      "webhook": true,
      "result": true
    },
    "filterKinds": {
      "automationId": "integer"
    }
  },
  "automation.goal_reached": {
    "group": "automation",
    "identity": "linked",
    "erasure": "delete",
    "anonymousProperties": [],
    "filterKeys": [
      "automationId"
    ],
    "uses": {
      "history": true,
      "count": true,
      "rule": true,
      "start": true,
      "exit": true,
      "goal": true,
      "wait": true,
      "webhook": true,
      "result": true
    },
    "filterKinds": {
      "automationId": "integer"
    }
  },
  "automation.exited": {
    "group": "automation",
    "identity": "linked",
    "erasure": "delete",
    "anonymousProperties": [],
    "filterKeys": [
      "automationId"
    ],
    "uses": {
      "history": true,
      "count": true,
      "rule": true,
      "start": true,
      "exit": true,
      "goal": true,
      "wait": true,
      "webhook": true,
      "result": true
    },
    "filterKinds": {
      "automationId": "integer"
    }
  },
  "automation.failed": {
    "group": "automation",
    "identity": "linked",
    "erasure": "delete",
    "anonymousProperties": [],
    "filterKeys": [
      "automationId"
    ],
    "uses": {
      "history": true,
      "count": true,
      "rule": false,
      "start": false,
      "exit": false,
      "goal": false,
      "wait": false,
      "webhook": true,
      "result": false
    },
    "filterKinds": {
      "automationId": "integer"
    }
  },
  "telegram.bound": {
    "group": "telegram",
    "identity": "linked",
    "erasure": "anonymize",
    "anonymousProperties": [],
    "filterKeys": [
      "integrationId"
    ],
    "channelUses": [
      {
        "channel": "telegram",
        "uses": {
          "history": true,
          "count": true,
          "rule": true,
          "start": true,
          "exit": true,
          "goal": true,
          "wait": true,
          "webhook": true,
          "result": true
        }
      }
    ],
    "filterKinds": {
      "integrationId": "integer"
    }
  },
  "telegram.unbound": {
    "group": "telegram",
    "identity": "linked",
    "erasure": "anonymize",
    "anonymousProperties": [],
    "filterKeys": [
      "integrationId",
      "via"
    ],
    "channelUses": [
      {
        "channel": "telegram",
        "uses": {
          "history": true,
          "count": true,
          "rule": false,
          "start": false,
          "exit": false,
          "goal": false,
          "wait": false,
          "webhook": true,
          "result": false
        }
      }
    ],
    "filterKinds": {
      "integrationId": "integer",
      "via": "string"
    }
  },
  "telegram.received": {
    "group": "telegram",
    "identity": "linked",
    "erasure": "delete",
    "anonymousProperties": [],
    "filterKeys": [
      "integrationId",
      "text"
    ],
    "channelUses": [
      {
        "channel": "telegram",
        "uses": {
          "history": true,
          "count": true,
          "rule": true,
          "start": true,
          "exit": true,
          "goal": true,
          "wait": true,
          "webhook": true,
          "result": false
        }
      }
    ],
    "filterKinds": {
      "integrationId": "integer",
      "text": "string"
    }
  },
  "telegram.unsubscribed": {
    "group": "telegram",
    "identity": "linked",
    "erasure": "anonymize",
    "anonymousProperties": [],
    "filterKeys": [
      "via",
      "scope",
      "integrationId"
    ],
    "channelUses": [
      {
        "channel": "telegram",
        "uses": {
          "history": true,
          "count": true,
          "rule": true,
          "start": true,
          "exit": true,
          "goal": true,
          "wait": true,
          "webhook": true,
          "result": false
        }
      }
    ],
    "filterKinds": {
      "via": "string",
      "scope": "string",
      "integrationId": "integer"
    }
  },
  "telegram.resubscribed": {
    "group": "telegram",
    "identity": "linked",
    "erasure": "delete",
    "anonymousProperties": [],
    "filterKeys": [
      "source",
      "via",
      "integrationId",
      "topicId",
      "automationId"
    ],
    "channelUses": [
      {
        "channel": "telegram",
        "uses": {
          "history": true,
          "count": true,
          "rule": true,
          "start": false,
          "exit": false,
          "goal": false,
          "wait": false,
          "webhook": true,
          "result": false
        }
      }
    ],
    "filterKinds": {
      "source": "string",
      "via": "string",
      "integrationId": "integer",
      "topicId": "integer",
      "automationId": "integer"
    }
  },
  "sms.received": {
    "group": "sms",
    "identity": "linked",
    "erasure": "delete",
    "anonymousProperties": [],
    "filterKeys": [
      "integrationId",
      "text"
    ],
    "channelUses": [
      {
        "channel": "sms",
        "uses": {
          "history": true,
          "count": true,
          "rule": true,
          "start": true,
          "exit": true,
          "goal": true,
          "wait": true,
          "webhook": true,
          "result": false
        }
      }
    ],
    "filterKinds": {
      "integrationId": "integer",
      "text": "string"
    }
  },
  "message.undelivered": {
    "group": "message",
    "identity": "optional",
    "erasure": "anonymize",
    "anonymousProperties": [
      "channel",
      "surface",
      "reason"
    ],
    "filterKeys": [
      "integrationId",
      "errorCode",
      "reason"
    ],
    "channelUses": [
      {
        "channel": "sms",
        "uses": {
          "history": true,
          "count": true,
          "rule": true,
          "start": true,
          "exit": true,
          "goal": true,
          "wait": true,
          "webhook": true,
          "result": false
        }
      },
      {
        "channel": "whatsapp",
        "uses": {
          "history": true,
          "count": true,
          "rule": true,
          "start": true,
          "exit": true,
          "goal": true,
          "wait": true,
          "webhook": true,
          "result": false
        }
      }
    ],
    "filterKinds": {
      "integrationId": "integer",
      "errorCode": "string",
      "reason": "string"
    }
  },
  "sms.confirmed": {
    "group": "sms",
    "identity": "optional",
    "erasure": "delete",
    "anonymousProperties": [],
    "filterKeys": [
      "provenance",
      "liftedRefusal"
    ],
    "channelUses": [
      {
        "channel": "sms",
        "uses": {
          "history": true,
          "count": true,
          "rule": true,
          "start": true,
          "exit": true,
          "goal": true,
          "wait": true,
          "webhook": true,
          "result": true
        }
      }
    ],
    "filterKinds": {
      "provenance": "string",
      "liftedRefusal": "boolean"
    }
  },
  "sms.unsubscribed": {
    "group": "sms",
    "identity": "linked",
    "erasure": "anonymize",
    "anonymousProperties": [],
    "filterKeys": [
      "via"
    ],
    "channelUses": [
      {
        "channel": "sms",
        "uses": {
          "history": true,
          "count": true,
          "rule": true,
          "start": true,
          "exit": true,
          "goal": true,
          "wait": true,
          "webhook": true,
          "result": false
        }
      }
    ],
    "filterKinds": {
      "via": "string"
    }
  },
  "email.engagement_tracking_granted": {
    "group": "email",
    "identity": "optional",
    "erasure": "delete",
    "anonymousProperties": [],
    "filterKeys": [
      "provenance"
    ],
    "channelUses": [
      {
        "channel": "email",
        "uses": {
          "history": true,
          "count": true,
          "rule": true,
          "start": true,
          "exit": true,
          "goal": true,
          "wait": true,
          "webhook": true,
          "result": true
        }
      }
    ],
    "filterKinds": {
      "provenance": "string"
    }
  },
  "email.engagement_tracking_denied": {
    "group": "email",
    "identity": "optional",
    "erasure": "anonymize",
    "anonymousProperties": [],
    "filterKeys": [
      "provenance"
    ],
    "channelUses": [
      {
        "channel": "email",
        "uses": {
          "history": true,
          "count": true,
          "rule": true,
          "start": true,
          "exit": true,
          "goal": true,
          "wait": true,
          "webhook": true,
          "result": true
        }
      }
    ],
    "filterKinds": {
      "provenance": "string"
    }
  },
  "sms.engagement_tracking_granted": {
    "group": "sms",
    "identity": "optional",
    "erasure": "delete",
    "anonymousProperties": [],
    "filterKeys": [
      "provenance"
    ],
    "channelUses": [
      {
        "channel": "sms",
        "uses": {
          "history": true,
          "count": true,
          "rule": true,
          "start": true,
          "exit": true,
          "goal": true,
          "wait": true,
          "webhook": true,
          "result": true
        }
      }
    ],
    "filterKinds": {
      "provenance": "string"
    }
  },
  "sms.engagement_tracking_denied": {
    "group": "sms",
    "identity": "optional",
    "erasure": "anonymize",
    "anonymousProperties": [],
    "filterKeys": [
      "provenance"
    ],
    "channelUses": [
      {
        "channel": "sms",
        "uses": {
          "history": true,
          "count": true,
          "rule": true,
          "start": true,
          "exit": true,
          "goal": true,
          "wait": true,
          "webhook": true,
          "result": true
        }
      }
    ],
    "filterKinds": {
      "provenance": "string"
    }
  },
  "telegram.engagement_tracking_granted": {
    "group": "telegram",
    "identity": "optional",
    "erasure": "delete",
    "anonymousProperties": [],
    "filterKeys": [
      "provenance"
    ],
    "channelUses": [
      {
        "channel": "telegram",
        "uses": {
          "history": true,
          "count": true,
          "rule": true,
          "start": true,
          "exit": true,
          "goal": true,
          "wait": true,
          "webhook": true,
          "result": true
        }
      }
    ],
    "filterKinds": {
      "provenance": "string"
    }
  },
  "telegram.engagement_tracking_denied": {
    "group": "telegram",
    "identity": "optional",
    "erasure": "anonymize",
    "anonymousProperties": [],
    "filterKeys": [
      "provenance"
    ],
    "channelUses": [
      {
        "channel": "telegram",
        "uses": {
          "history": true,
          "count": true,
          "rule": true,
          "start": true,
          "exit": true,
          "goal": true,
          "wait": true,
          "webhook": true,
          "result": true
        }
      }
    ],
    "filterKinds": {
      "provenance": "string"
    }
  },
  "whatsapp.received": {
    "group": "whatsapp",
    "identity": "linked",
    "erasure": "delete",
    "anonymousProperties": [],
    "filterKeys": [
      "integrationId",
      "text"
    ],
    "channelUses": [
      {
        "channel": "whatsapp",
        "uses": {
          "history": true,
          "count": true,
          "rule": true,
          "start": true,
          "exit": true,
          "goal": true,
          "wait": true,
          "webhook": true,
          "result": false
        }
      }
    ],
    "filterKinds": {
      "integrationId": "integer",
      "text": "string"
    }
  },
  "whatsapp.read": {
    "group": "whatsapp",
    "identity": "optional",
    "erasure": "anonymize",
    "anonymousProperties": [
      "surface"
    ],
    "filterKeys": [
      "integrationId"
    ],
    "channelUses": [
      {
        "channel": "whatsapp",
        "uses": {
          "history": true,
          "count": true,
          "rule": true,
          "start": false,
          "exit": false,
          "goal": false,
          "wait": false,
          "webhook": true,
          "result": false
        }
      }
    ],
    "filterKinds": {
      "integrationId": "integer"
    }
  },
  "whatsapp.confirmed": {
    "group": "whatsapp",
    "identity": "optional",
    "erasure": "delete",
    "anonymousProperties": [],
    "filterKeys": [
      "provenance",
      "liftedRefusal"
    ],
    "channelUses": [
      {
        "channel": "whatsapp",
        "uses": {
          "history": true,
          "count": true,
          "rule": true,
          "start": true,
          "exit": true,
          "goal": true,
          "wait": true,
          "webhook": true,
          "result": true
        }
      }
    ],
    "filterKinds": {
      "provenance": "string",
      "liftedRefusal": "boolean"
    }
  },
  "whatsapp.unsubscribed": {
    "group": "whatsapp",
    "identity": "linked",
    "erasure": "anonymize",
    "anonymousProperties": [],
    "filterKeys": [
      "via",
      "scope"
    ],
    "channelUses": [
      {
        "channel": "whatsapp",
        "uses": {
          "history": true,
          "count": true,
          "rule": true,
          "start": true,
          "exit": true,
          "goal": true,
          "wait": true,
          "webhook": true,
          "result": false
        }
      }
    ],
    "filterKinds": {
      "via": "string",
      "scope": "string"
    }
  },
  "whatsapp.resubscribed": {
    "group": "whatsapp",
    "identity": "linked",
    "erasure": "delete",
    "anonymousProperties": [],
    "filterKeys": [
      "source",
      "via",
      "topicId",
      "automationId"
    ],
    "channelUses": [
      {
        "channel": "whatsapp",
        "uses": {
          "history": true,
          "count": true,
          "rule": true,
          "start": false,
          "exit": false,
          "goal": false,
          "wait": false,
          "webhook": true,
          "result": false
        }
      }
    ],
    "filterKinds": {
      "source": "string",
      "via": "string",
      "topicId": "integer",
      "automationId": "integer"
    }
  },
  "whatsapp.number_changed": {
    "group": "whatsapp",
    "identity": "linked",
    "erasure": "anonymize",
    "anonymousProperties": [],
    "filterKeys": [],
    "channelUses": [
      {
        "channel": "whatsapp",
        "uses": {
          "history": true,
          "count": true,
          "rule": true,
          "start": true,
          "exit": true,
          "goal": true,
          "wait": true,
          "webhook": true,
          "result": true
        }
      }
    ],
    "filterKinds": {}
  },
  "whatsapp.engagement_tracking_granted": {
    "group": "whatsapp",
    "identity": "optional",
    "erasure": "delete",
    "anonymousProperties": [],
    "filterKeys": [
      "provenance"
    ],
    "channelUses": [
      {
        "channel": "whatsapp",
        "uses": {
          "history": true,
          "count": true,
          "rule": true,
          "start": true,
          "exit": true,
          "goal": true,
          "wait": true,
          "webhook": true,
          "result": true
        }
      }
    ],
    "filterKinds": {
      "provenance": "string"
    }
  },
  "whatsapp.engagement_tracking_denied": {
    "group": "whatsapp",
    "identity": "optional",
    "erasure": "anonymize",
    "anonymousProperties": [],
    "filterKeys": [
      "provenance"
    ],
    "channelUses": [
      {
        "channel": "whatsapp",
        "uses": {
          "history": true,
          "count": true,
          "rule": true,
          "start": true,
          "exit": true,
          "goal": true,
          "wait": true,
          "webhook": true,
          "result": true
        }
      }
    ],
    "filterKinds": {
      "provenance": "string"
    }
  },
  "email.resubscribed": {
    "group": "email",
    "identity": "linked",
    "erasure": "delete",
    "anonymousProperties": [],
    "filterKeys": [
      "source",
      "via",
      "topicId",
      "automationId"
    ],
    "channelUses": [
      {
        "channel": "email",
        "uses": {
          "history": true,
          "count": true,
          "rule": true,
          "start": false,
          "exit": false,
          "goal": false,
          "wait": false,
          "webhook": true,
          "result": false
        }
      }
    ],
    "filterKinds": {
      "source": "string",
      "via": "string",
      "topicId": "integer",
      "automationId": "integer"
    }
  },
  "contact.consent_superseded": {
    "group": "contact",
    "identity": "optional",
    "erasure": "anonymize",
    "anonymousProperties": [],
    "filterKeys": [],
    "channelUses": [
      {
        "channel": "email",
        "uses": {
          "history": true,
          "count": false,
          "rule": false,
          "start": false,
          "exit": false,
          "goal": false,
          "wait": false,
          "webhook": true,
          "result": false
        }
      },
      {
        "channel": "sms",
        "uses": {
          "history": true,
          "count": false,
          "rule": false,
          "start": false,
          "exit": false,
          "goal": false,
          "wait": false,
          "webhook": true,
          "result": false
        }
      },
      {
        "channel": "telegram",
        "uses": {
          "history": true,
          "count": false,
          "rule": false,
          "start": false,
          "exit": false,
          "goal": false,
          "wait": false,
          "webhook": true,
          "result": false
        }
      },
      {
        "channel": "whatsapp",
        "uses": {
          "history": true,
          "count": false,
          "rule": false,
          "start": false,
          "exit": false,
          "goal": false,
          "wait": false,
          "webhook": true,
          "result": false
        }
      }
    ],
    "filterKinds": {}
  },
  "contact.opt_outs_carried": {
    "group": "contact",
    "identity": "linked",
    "erasure": "delete",
    "anonymousProperties": [],
    "filterKeys": [],
    "channelUses": [
      {
        "channel": "email",
        "uses": {
          "history": true,
          "count": false,
          "rule": false,
          "start": false,
          "exit": false,
          "goal": false,
          "wait": false,
          "webhook": true,
          "result": false
        }
      },
      {
        "channel": "sms",
        "uses": {
          "history": true,
          "count": false,
          "rule": false,
          "start": false,
          "exit": false,
          "goal": false,
          "wait": false,
          "webhook": true,
          "result": false
        }
      },
      {
        "channel": "whatsapp",
        "uses": {
          "history": true,
          "count": false,
          "rule": false,
          "start": false,
          "exit": false,
          "goal": false,
          "wait": false,
          "webhook": true,
          "result": false
        }
      }
    ],
    "filterKinds": {}
  }
} as const satisfies Record<SystemEventAction, object>
