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
 * The data of `email.unsubscribed`: an email's data, which names the Topic when the address left one (ADR 0276). `sendingSource` is then `topic`, and `broadcastId` and `automationId` go on naming the message whose link was used, when there was one
*/
class EmailUnsubscribedWebhookData implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new EmailUnsubscribedWebhookData and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return EmailUnsubscribedWebhookData
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): EmailUnsubscribedWebhookData {
        return new EmailUnsubscribedWebhookData();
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
     * Gets the automationId property value. The Automation the email came from; null for any other email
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
     * Gets the automationStep property value. The Automation message's version and Step; null for any other email
     * @return WebhookAutomationStep|null
    */
    public function getAutomationStep(): ?WebhookAutomationStep {
        $val = $this->getBackingStore()->get('automationStep');
        if (is_null($val) || $val instanceof WebhookAutomationStep) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'automationStep'");
    }

    /**
     * Gets the BackingStore property value. Stores model information.
     * @return BackingStore
    */
    public function getBackingStore(): BackingStore {
        return $this->backingStore;
    }

    /**
     * Gets the broadcastId property value. The Broadcast the email came from; null for any other email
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
     * Gets the captured property value. Whether the email went to a sender that delivers nowhere outside (a Test inbox)
     * @return bool|null
    */
    public function getCaptured(): ?bool {
        $val = $this->getBackingStore()->get('captured');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'captured'");
    }

    /**
     * Gets the contactId property value. The contactId property
     * @return EntityId|null
    */
    public function getContactId(): ?EntityId {
        $val = $this->getBackingStore()->get('contactId');
        if (is_null($val) || $val instanceof EntityId) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'contactId'");
    }

    /**
     * Gets the email property value. The address the email went to
     * @return string|null
    */
    public function getEmail(): ?string {
        $val = $this->getBackingStore()->get('email');
        if (is_null($val) || is_string($val)) {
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
            'automationStep' => fn(ParseNode $n) => $o->setAutomationStep($n->getObjectValue([WebhookAutomationStep::class, 'createFromDiscriminatorValue'])),
            'broadcastId' => fn(ParseNode $n) => $o->setBroadcastId($n->getObjectValue([EntityId::class, 'createFromDiscriminatorValue'])),
            'captured' => fn(ParseNode $n) => $o->setCaptured($n->getBooleanValue()),
            'contactId' => fn(ParseNode $n) => $o->setContactId($n->getObjectValue([EntityId::class, 'createFromDiscriminatorValue'])),
            'email' => fn(ParseNode $n) => $o->setEmail($n->getStringValue()),
            'machine' => fn(ParseNode $n) => $o->setMachine($n->getBooleanValue()),
            'observedAt' => fn(ParseNode $n) => $o->setObservedAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'outboundMessageId' => fn(ParseNode $n) => $o->setOutboundMessageId($n->getObjectValue([EntityId::class, 'createFromDiscriminatorValue'])),
            'providerMessageId' => fn(ParseNode $n) => $o->setProviderMessageId($n->getObjectValue([EmailUnsubscribedWebhookData_providerMessageId::class, 'createFromDiscriminatorValue'])),
            'sendingDomain' => fn(ParseNode $n) => $o->setSendingDomain($n->getObjectValue([EmailUnsubscribedWebhookData_sendingDomain::class, 'createFromDiscriminatorValue'])),
            'sendingSource' => fn(ParseNode $n) => $o->setSendingSource($n->getEnumValue(SendingSourceKind::class)),
            'surface' => fn(ParseNode $n) => $o->setSurface($n->getEnumValue(MessageSurface::class)),
            'topicId' => fn(ParseNode $n) => $o->setTopicId($n->getObjectValue([EntityId::class, 'createFromDiscriminatorValue'])),
            'url' => fn(ParseNode $n) => $o->setUrl($n->getObjectValue([EmailUnsubscribedWebhookData_url::class, 'createFromDiscriminatorValue'])),
            'via' => fn(ParseNode $n) => $o->setVia($n->getEnumValue(OptOutVia::class)),
        ];
    }

    /**
     * Gets the machine property value. Whether software, not the person, opened or clicked
     * @return bool|null
    */
    public function getMachine(): ?bool {
        $val = $this->getBackingStore()->get('machine');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'machine'");
    }

    /**
     * Gets the observedAt property value. When the provider or the tracker observed it; null when it was not observed apart from the event
     * @return Timestamp|null
    */
    public function getObservedAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('observedAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'observedAt'");
    }

    /**
     * Gets the outboundMessageId property value. The Message the event is about
     * @return EntityId|null
    */
    public function getOutboundMessageId(): ?EntityId {
        $val = $this->getBackingStore()->get('outboundMessageId');
        if (is_null($val) || $val instanceof EntityId) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'outboundMessageId'");
    }

    /**
     * Gets the providerMessageId property value. The provider's id of the message
     * @return EmailUnsubscribedWebhookData_providerMessageId|null
    */
    public function getProviderMessageId(): ?EmailUnsubscribedWebhookData_providerMessageId {
        $val = $this->getBackingStore()->get('providerMessageId');
        if (is_null($val) || $val instanceof EmailUnsubscribedWebhookData_providerMessageId) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'providerMessageId'");
    }

    /**
     * Gets the sendingDomain property value. The Sending domain the email was sent from
     * @return EmailUnsubscribedWebhookData_sendingDomain|null
    */
    public function getSendingDomain(): ?EmailUnsubscribedWebhookData_sendingDomain {
        $val = $this->getBackingStore()->get('sendingDomain');
        if (is_null($val) || $val instanceof EmailUnsubscribedWebhookData_sendingDomain) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'sendingDomain'");
    }

    /**
     * Gets the sendingSource property value. The kind of the Sending source the email was sent under
     * @return SendingSourceKind|null
    */
    public function getSendingSource(): ?SendingSourceKind {
        $val = $this->getBackingStore()->get('sendingSource');
        if (is_null($val) || $val instanceof SendingSourceKind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'sendingSource'");
    }

    /**
     * Gets the surface property value. The surface that sent the email
     * @return MessageSurface|null
    */
    public function getSurface(): ?MessageSurface {
        $val = $this->getBackingStore()->get('surface');
        if (is_null($val) || $val instanceof MessageSurface) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'surface'");
    }

    /**
     * Gets the topicId property value. The Topic of a `topic` Sending source; null on every other kind
     * @return EntityId|null
    */
    public function getTopicId(): ?EntityId {
        $val = $this->getBackingStore()->get('topicId');
        if (is_null($val) || $val instanceof EntityId) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'topicId'");
    }

    /**
     * Gets the url property value. The link of a click; null for any other event
     * @return EmailUnsubscribedWebhookData_url|null
    */
    public function getUrl(): ?EmailUnsubscribedWebhookData_url {
        $val = $this->getBackingStore()->get('url');
        if (is_null($val) || $val instanceof EmailUnsubscribedWebhookData_url) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'url'");
    }

    /**
     * Gets the via property value. How the person unsubscribed, on `email.unsubscribed`; null on every other event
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
        $writer->writeObjectValue('automationStep', $this->getAutomationStep());
        $writer->writeObjectValue('broadcastId', $this->getBroadcastId());
        $writer->writeBooleanValue('captured', $this->getCaptured());
        $writer->writeObjectValue('contactId', $this->getContactId());
        $writer->writeStringValue('email', $this->getEmail());
        $writer->writeBooleanValue('machine', $this->getMachine());
        $writer->writeObjectValue('observedAt', $this->getObservedAt());
        $writer->writeObjectValue('outboundMessageId', $this->getOutboundMessageId());
        $writer->writeObjectValue('providerMessageId', $this->getProviderMessageId());
        $writer->writeObjectValue('sendingDomain', $this->getSendingDomain());
        $writer->writeEnumValue('sendingSource', $this->getSendingSource());
        $writer->writeEnumValue('surface', $this->getSurface());
        $writer->writeObjectValue('topicId', $this->getTopicId());
        $writer->writeObjectValue('url', $this->getUrl());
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
     * Sets the automationId property value. The Automation the email came from; null for any other email
     * @param EntityId|null $value Value to set for the automationId property.
    */
    public function setAutomationId(?EntityId $value): void {
        $this->getBackingStore()->set('automationId', $value);
    }

    /**
     * Sets the automationStep property value. The Automation message's version and Step; null for any other email
     * @param WebhookAutomationStep|null $value Value to set for the automationStep property.
    */
    public function setAutomationStep(?WebhookAutomationStep $value): void {
        $this->getBackingStore()->set('automationStep', $value);
    }

    /**
     * Sets the BackingStore property value. Stores model information.
     * @param BackingStore $value Value to set for the BackingStore property.
    */
    public function setBackingStore(BackingStore $value): void {
        $this->backingStore = $value;
    }

    /**
     * Sets the broadcastId property value. The Broadcast the email came from; null for any other email
     * @param EntityId|null $value Value to set for the broadcastId property.
    */
    public function setBroadcastId(?EntityId $value): void {
        $this->getBackingStore()->set('broadcastId', $value);
    }

    /**
     * Sets the captured property value. Whether the email went to a sender that delivers nowhere outside (a Test inbox)
     * @param bool|null $value Value to set for the captured property.
    */
    public function setCaptured(?bool $value): void {
        $this->getBackingStore()->set('captured', $value);
    }

    /**
     * Sets the contactId property value. The contactId property
     * @param EntityId|null $value Value to set for the contactId property.
    */
    public function setContactId(?EntityId $value): void {
        $this->getBackingStore()->set('contactId', $value);
    }

    /**
     * Sets the email property value. The address the email went to
     * @param string|null $value Value to set for the email property.
    */
    public function setEmail(?string $value): void {
        $this->getBackingStore()->set('email', $value);
    }

    /**
     * Sets the machine property value. Whether software, not the person, opened or clicked
     * @param bool|null $value Value to set for the machine property.
    */
    public function setMachine(?bool $value): void {
        $this->getBackingStore()->set('machine', $value);
    }

    /**
     * Sets the observedAt property value. When the provider or the tracker observed it; null when it was not observed apart from the event
     * @param Timestamp|null $value Value to set for the observedAt property.
    */
    public function setObservedAt(?Timestamp $value): void {
        $this->getBackingStore()->set('observedAt', $value);
    }

    /**
     * Sets the outboundMessageId property value. The Message the event is about
     * @param EntityId|null $value Value to set for the outboundMessageId property.
    */
    public function setOutboundMessageId(?EntityId $value): void {
        $this->getBackingStore()->set('outboundMessageId', $value);
    }

    /**
     * Sets the providerMessageId property value. The provider's id of the message
     * @param EmailUnsubscribedWebhookData_providerMessageId|null $value Value to set for the providerMessageId property.
    */
    public function setProviderMessageId(?EmailUnsubscribedWebhookData_providerMessageId $value): void {
        $this->getBackingStore()->set('providerMessageId', $value);
    }

    /**
     * Sets the sendingDomain property value. The Sending domain the email was sent from
     * @param EmailUnsubscribedWebhookData_sendingDomain|null $value Value to set for the sendingDomain property.
    */
    public function setSendingDomain(?EmailUnsubscribedWebhookData_sendingDomain $value): void {
        $this->getBackingStore()->set('sendingDomain', $value);
    }

    /**
     * Sets the sendingSource property value. The kind of the Sending source the email was sent under
     * @param SendingSourceKind|null $value Value to set for the sendingSource property.
    */
    public function setSendingSource(?SendingSourceKind $value): void {
        $this->getBackingStore()->set('sendingSource', $value);
    }

    /**
     * Sets the surface property value. The surface that sent the email
     * @param MessageSurface|null $value Value to set for the surface property.
    */
    public function setSurface(?MessageSurface $value): void {
        $this->getBackingStore()->set('surface', $value);
    }

    /**
     * Sets the topicId property value. The Topic of a `topic` Sending source; null on every other kind
     * @param EntityId|null $value Value to set for the topicId property.
    */
    public function setTopicId(?EntityId $value): void {
        $this->getBackingStore()->set('topicId', $value);
    }

    /**
     * Sets the url property value. The link of a click; null for any other event
     * @param EmailUnsubscribedWebhookData_url|null $value Value to set for the url property.
    */
    public function setUrl(?EmailUnsubscribedWebhookData_url $value): void {
        $this->getBackingStore()->set('url', $value);
    }

    /**
     * Sets the via property value. How the person unsubscribed, on `email.unsubscribed`; null on every other event
     * @param OptOutVia|null $value Value to set for the via property.
    */
    public function setVia(?OptOutVia $value): void {
        $this->getBackingStore()->set('via', $value);
    }

}
