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
 * The final outcome of one logical Outbound message.
*/
class MessageOutcomeWebhookData implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new MessageOutcomeWebhookData and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return MessageOutcomeWebhookData
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): MessageOutcomeWebhookData {
        return new MessageOutcomeWebhookData();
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
     * Gets the automationStep property value. The automationStep property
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
     * Gets the captured property value. The captured property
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
     * Gets the channel property value. A Channel a Contact has a Channel state on
     * @return ChannelStateChannel|null
    */
    public function getChannel(): ?ChannelStateChannel {
        $val = $this->getBackingStore()->get('channel');
        if (is_null($val) || $val instanceof ChannelStateChannel) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'channel'");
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
     * Gets the destination property value. The destination property
     * @return MessageOutcomeWebhookData_destination|null
    */
    public function getDestination(): ?MessageOutcomeWebhookData_destination {
        $val = $this->getBackingStore()->get('destination');
        if (is_null($val) || $val instanceof MessageOutcomeWebhookData_destination) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'destination'");
    }

    /**
     * Gets the email property value. The email property
     * @return MessageOutcomeWebhookData_email|null
    */
    public function getEmail(): ?MessageOutcomeWebhookData_email {
        $val = $this->getBackingStore()->get('email');
        if (is_null($val) || $val instanceof MessageOutcomeWebhookData_email) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'email'");
    }

    /**
     * Gets the enrollmentId property value. The enrollmentId property
     * @return EntityId|null
    */
    public function getEnrollmentId(): ?EntityId {
        $val = $this->getBackingStore()->get('enrollmentId');
        if (is_null($val) || $val instanceof EntityId) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'enrollmentId'");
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
            'channel' => fn(ParseNode $n) => $o->setChannel($n->getEnumValue(ChannelStateChannel::class)),
            'contactId' => fn(ParseNode $n) => $o->setContactId($n->getObjectValue([EntityId::class, 'createFromDiscriminatorValue'])),
            'destination' => fn(ParseNode $n) => $o->setDestination($n->getObjectValue([MessageOutcomeWebhookData_destination::class, 'createFromDiscriminatorValue'])),
            'email' => fn(ParseNode $n) => $o->setEmail($n->getObjectValue([MessageOutcomeWebhookData_email::class, 'createFromDiscriminatorValue'])),
            'enrollmentId' => fn(ParseNode $n) => $o->setEnrollmentId($n->getObjectValue([EntityId::class, 'createFromDiscriminatorValue'])),
            'integrationId' => fn(ParseNode $n) => $o->setIntegrationId($n->getObjectValue([EntityId::class, 'createFromDiscriminatorValue'])),
            'outboundMessageId' => fn(ParseNode $n) => $o->setOutboundMessageId($n->getStringValue()),
            'providerMessageId' => fn(ParseNode $n) => $o->setProviderMessageId($n->getObjectValue([MessageOutcomeWebhookData_providerMessageId::class, 'createFromDiscriminatorValue'])),
            'reason' => fn(ParseNode $n) => $o->setReason($n->getEnumValue(MessageOutcomeReason::class)),
            'sendingDomain' => fn(ParseNode $n) => $o->setSendingDomain($n->getObjectValue([MessageOutcomeWebhookData_sendingDomain::class, 'createFromDiscriminatorValue'])),
            'sendingSource' => fn(ParseNode $n) => $o->setSendingSource($n->getEnumValue(SendingSourceKind::class)),
            'surface' => fn(ParseNode $n) => $o->setSurface($n->getEnumValue(MessageSurface::class)),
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
     * Gets the outboundMessageId property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @return string|null
    */
    public function getOutboundMessageId(): ?string {
        $val = $this->getBackingStore()->get('outboundMessageId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'outboundMessageId'");
    }

    /**
     * Gets the providerMessageId property value. The providerMessageId property
     * @return MessageOutcomeWebhookData_providerMessageId|null
    */
    public function getProviderMessageId(): ?MessageOutcomeWebhookData_providerMessageId {
        $val = $this->getBackingStore()->get('providerMessageId');
        if (is_null($val) || $val instanceof MessageOutcomeWebhookData_providerMessageId) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'providerMessageId'");
    }

    /**
     * Gets the reason property value. The reason property
     * @return MessageOutcomeReason|null
    */
    public function getReason(): ?MessageOutcomeReason {
        $val = $this->getBackingStore()->get('reason');
        if (is_null($val) || $val instanceof MessageOutcomeReason) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'reason'");
    }

    /**
     * Gets the sendingDomain property value. The sendingDomain property
     * @return MessageOutcomeWebhookData_sendingDomain|null
    */
    public function getSendingDomain(): ?MessageOutcomeWebhookData_sendingDomain {
        $val = $this->getBackingStore()->get('sendingDomain');
        if (is_null($val) || $val instanceof MessageOutcomeWebhookData_sendingDomain) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'sendingDomain'");
    }

    /**
     * Gets the sendingSource property value. The sendingSource property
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
     * Gets the surface property value. The part of the product that asked for a send: the kind of its Outbound message, or a Test send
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
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('automationId', $this->getAutomationId());
        $writer->writeObjectValue('automationStep', $this->getAutomationStep());
        $writer->writeObjectValue('broadcastId', $this->getBroadcastId());
        $writer->writeBooleanValue('captured', $this->getCaptured());
        $writer->writeEnumValue('channel', $this->getChannel());
        $writer->writeObjectValue('contactId', $this->getContactId());
        $writer->writeObjectValue('destination', $this->getDestination());
        $writer->writeObjectValue('email', $this->getEmail());
        $writer->writeObjectValue('enrollmentId', $this->getEnrollmentId());
        $writer->writeObjectValue('integrationId', $this->getIntegrationId());
        $writer->writeStringValue('outboundMessageId', $this->getOutboundMessageId());
        $writer->writeObjectValue('providerMessageId', $this->getProviderMessageId());
        $writer->writeEnumValue('reason', $this->getReason());
        $writer->writeObjectValue('sendingDomain', $this->getSendingDomain());
        $writer->writeEnumValue('sendingSource', $this->getSendingSource());
        $writer->writeEnumValue('surface', $this->getSurface());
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
     * Sets the automationStep property value. The automationStep property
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
     * Sets the broadcastId property value. The broadcastId property
     * @param EntityId|null $value Value to set for the broadcastId property.
    */
    public function setBroadcastId(?EntityId $value): void {
        $this->getBackingStore()->set('broadcastId', $value);
    }

    /**
     * Sets the captured property value. The captured property
     * @param bool|null $value Value to set for the captured property.
    */
    public function setCaptured(?bool $value): void {
        $this->getBackingStore()->set('captured', $value);
    }

    /**
     * Sets the channel property value. A Channel a Contact has a Channel state on
     * @param ChannelStateChannel|null $value Value to set for the channel property.
    */
    public function setChannel(?ChannelStateChannel $value): void {
        $this->getBackingStore()->set('channel', $value);
    }

    /**
     * Sets the contactId property value. The contactId property
     * @param EntityId|null $value Value to set for the contactId property.
    */
    public function setContactId(?EntityId $value): void {
        $this->getBackingStore()->set('contactId', $value);
    }

    /**
     * Sets the destination property value. The destination property
     * @param MessageOutcomeWebhookData_destination|null $value Value to set for the destination property.
    */
    public function setDestination(?MessageOutcomeWebhookData_destination $value): void {
        $this->getBackingStore()->set('destination', $value);
    }

    /**
     * Sets the email property value. The email property
     * @param MessageOutcomeWebhookData_email|null $value Value to set for the email property.
    */
    public function setEmail(?MessageOutcomeWebhookData_email $value): void {
        $this->getBackingStore()->set('email', $value);
    }

    /**
     * Sets the enrollmentId property value. The enrollmentId property
     * @param EntityId|null $value Value to set for the enrollmentId property.
    */
    public function setEnrollmentId(?EntityId $value): void {
        $this->getBackingStore()->set('enrollmentId', $value);
    }

    /**
     * Sets the integrationId property value. The integrationId property
     * @param EntityId|null $value Value to set for the integrationId property.
    */
    public function setIntegrationId(?EntityId $value): void {
        $this->getBackingStore()->set('integrationId', $value);
    }

    /**
     * Sets the outboundMessageId property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @param string|null $value Value to set for the outboundMessageId property.
    */
    public function setOutboundMessageId(?string $value): void {
        $this->getBackingStore()->set('outboundMessageId', $value);
    }

    /**
     * Sets the providerMessageId property value. The providerMessageId property
     * @param MessageOutcomeWebhookData_providerMessageId|null $value Value to set for the providerMessageId property.
    */
    public function setProviderMessageId(?MessageOutcomeWebhookData_providerMessageId $value): void {
        $this->getBackingStore()->set('providerMessageId', $value);
    }

    /**
     * Sets the reason property value. The reason property
     * @param MessageOutcomeReason|null $value Value to set for the reason property.
    */
    public function setReason(?MessageOutcomeReason $value): void {
        $this->getBackingStore()->set('reason', $value);
    }

    /**
     * Sets the sendingDomain property value. The sendingDomain property
     * @param MessageOutcomeWebhookData_sendingDomain|null $value Value to set for the sendingDomain property.
    */
    public function setSendingDomain(?MessageOutcomeWebhookData_sendingDomain $value): void {
        $this->getBackingStore()->set('sendingDomain', $value);
    }

    /**
     * Sets the sendingSource property value. The sendingSource property
     * @param SendingSourceKind|null $value Value to set for the sendingSource property.
    */
    public function setSendingSource(?SendingSourceKind $value): void {
        $this->getBackingStore()->set('sendingSource', $value);
    }

    /**
     * Sets the surface property value. The part of the product that asked for a send: the kind of its Outbound message, or a Test send
     * @param MessageSurface|null $value Value to set for the surface property.
    */
    public function setSurface(?MessageSurface $value): void {
        $this->getBackingStore()->set('surface', $value);
    }

}
