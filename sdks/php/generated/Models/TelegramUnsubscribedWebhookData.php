<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * The data of `telegram.unsubscribed`
*/
class TelegramUnsubscribedWebhookData implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new TelegramUnsubscribedWebhookData and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return TelegramUnsubscribedWebhookData
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): TelegramUnsubscribedWebhookData {
        return new TelegramUnsubscribedWebhookData();
    }

    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return array<string, mixed>|null
    */
    public function getAdditionalData(): ?array {
        $val = $this->getBackingStore()->get('additionalData');
        if (is_null($val) || is_array($val)) {
            /** @var array<string, mixed>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'additionalData'");
    }

    /**
     * Gets the automationId property value. The automationId property
     * @return EntityId|null
    */
    public function getAutomationId(): ?EntityId {
        $val = $this->getBackingStore()->get('automationId');
        if (is_null($val) || $val instanceof EntityId) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'automationId'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the broadcastId property value. The broadcastId property
     * @return EntityId|null
    */
    public function getBroadcastId(): ?EntityId {
        $val = $this->getBackingStore()->get('broadcastId');
        if (is_null($val) || $val instanceof EntityId) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'broadcastId'");
    }

    /**
     * Gets the contactId property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @return string|null
    */
    public function getContactId(): ?string {
        $val = $this->getBackingStore()->get('contactId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'contactId'");
    }

    /**
     * Gets the email property value. The email property
     * @return TelegramUnsubscribedWebhookData_email|null
    */
    public function getEmail(): ?TelegramUnsubscribedWebhookData_email {
        $val = $this->getBackingStore()->get('email');
        if (is_null($val) || $val instanceof TelegramUnsubscribedWebhookData_email) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'email'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'automationId' => fn(ParseNode $n) => $o->setAutomationId($n->getObjectValue([EntityId::class, 'createFromDiscriminatorValue'])),
            'broadcastId' => fn(ParseNode $n) => $o->setBroadcastId($n->getObjectValue([EntityId::class, 'createFromDiscriminatorValue'])),
            'contactId' => fn(ParseNode $n) => $o->setContactId($n->getStringValue()),
            'email' => fn(ParseNode $n) => $o->setEmail($n->getObjectValue([TelegramUnsubscribedWebhookData_email::class, 'createFromDiscriminatorValue'])),
            'integrationId' => fn(ParseNode $n) => $o->setIntegrationId($n->getObjectValue([EntityId::class, 'createFromDiscriminatorValue'])),
            'scope' => fn(ParseNode $n) => $o->setScope($n->getObjectValue([TelegramOptOutWebhookScope::class, 'createFromDiscriminatorValue'])),
            'via' => fn(ParseNode $n) => $o->setVia($n->getEnumValue(OptOutVia::class)),
        ];
    }

    /**
     * Gets the integrationId property value. The integrationId property
     * @return EntityId|null
    */
    public function getIntegrationId(): ?EntityId {
        $val = $this->getBackingStore()->get('integrationId');
        if (is_null($val) || $val instanceof EntityId) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'integrationId'");
    }

    /**
     * Gets the scope property value. The Sending source the Telegram user left. Chat and provider stops cover everything.
     * @return TelegramOptOutWebhookScope|null
    */
    public function getScope(): ?TelegramOptOutWebhookScope {
        $val = $this->getBackingStore()->get('scope');
        if (is_null($val) || $val instanceof TelegramOptOutWebhookScope) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'scope'");
    }

    /**
     * Gets the via property value. How a person stopped on a Channel (ADR 0077, ADR 0213): a STOP keyword or `/stop` (keyword), a message's unsubscribe button (button) or link, on email the page that link leads to (link), a mailbox provider's one-click request on an email's `List-Unsubscribe` link (one_click), a blocked bot (block), a send the provider refused because the person had stopped at the provider (refused_send), an opt-out recorded by hand in the app or by an Agent connection, which reached the Workspace by another route (manual), one recorded through the external API by an API token (api), the one opt-out the customer's server lifts (ADR 0270), one brought by an import from another platform (imported), one carried from the Contact's previous email or phone when it changed (address_change), or one a Rule's Action or an Automation's Step recorded (action, ADR 0277)
     * @return OptOutVia|null
    */
    public function getVia(): ?OptOutVia {
        $val = $this->getBackingStore()->get('via');
        if (is_null($val) || $val instanceof OptOutVia) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'via'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('automationId', $this->getAutomationId());
        $writer->writeObjectValue('broadcastId', $this->getBroadcastId());
        $writer->writeStringValue('contactId', $this->getContactId());
        $writer->writeObjectValue('email', $this->getEmail());
        $writer->writeObjectValue('integrationId', $this->getIntegrationId());
        $writer->writeObjectValue('scope', $this->getScope());
        $writer->writeEnumValue('via', $this->getVia());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param array<string,mixed> $value Value to set for the AdditionalData property.
    */
    public function setAdditionalData(?array $value): void {
        $this->getBackingStore()->set('additionalData', $value);
    }

    /**
     * Sets the automationId property value. The automationId property
     * @param EntityId|null $value Value to set for the automationId property.
    */
    public function setAutomationId(?EntityId $value): void {
        $this->getBackingStore()->set('automationId', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the broadcastId property value. The broadcastId property
     * @param EntityId|null $value Value to set for the broadcastId property.
    */
    public function setBroadcastId(?EntityId $value): void {
        $this->getBackingStore()->set('broadcastId', $value);
    }

    /**
     * Sets the contactId property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @param string|null $value Value to set for the contactId property.
    */
    public function setContactId(?string $value): void {
        $this->getBackingStore()->set('contactId', $value);
    }

    /**
     * Sets the email property value. The email property
     * @param TelegramUnsubscribedWebhookData_email|null $value Value to set for the email property.
    */
    public function setEmail(?TelegramUnsubscribedWebhookData_email $value): void {
        $this->getBackingStore()->set('email', $value);
    }

    /**
     * Sets the integrationId property value. The integrationId property
     * @param EntityId|null $value Value to set for the integrationId property.
    */
    public function setIntegrationId(?EntityId $value): void {
        $this->getBackingStore()->set('integrationId', $value);
    }

    /**
     * Sets the scope property value. The Sending source the Telegram user left. Chat and provider stops cover everything.
     * @param TelegramOptOutWebhookScope|null $value Value to set for the scope property.
    */
    public function setScope(?TelegramOptOutWebhookScope $value): void {
        $this->getBackingStore()->set('scope', $value);
    }

    /**
     * Sets the via property value. How a person stopped on a Channel (ADR 0077, ADR 0213): a STOP keyword or `/stop` (keyword), a message's unsubscribe button (button) or link, on email the page that link leads to (link), a mailbox provider's one-click request on an email's `List-Unsubscribe` link (one_click), a blocked bot (block), a send the provider refused because the person had stopped at the provider (refused_send), an opt-out recorded by hand in the app or by an Agent connection, which reached the Workspace by another route (manual), one recorded through the external API by an API token (api), the one opt-out the customer's server lifts (ADR 0270), one brought by an import from another platform (imported), one carried from the Contact's previous email or phone when it changed (address_change), or one a Rule's Action or an Automation's Step recorded (action, ADR 0277)
     * @param OptOutVia|null $value Value to set for the via property.
    */
    public function setVia(?OptOutVia $value): void {
        $this->getBackingStore()->set('via', $value);
    }

}
