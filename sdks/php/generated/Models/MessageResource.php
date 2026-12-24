<?php

namespace Sphericon\Generated\Models;

use DateTime;
use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;

/**
 * One message the Workspace sent or decided not to send, on any Channel: what asked for it, where itsdelivery is, and why it was skipped or failed. Its `deliveryState` moves as the delivery does:`pending`, then `sent`, then `delivered`, `bounced` or `undelivered`.
*/
class MessageResource implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new MessageResource and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return MessageResource
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): MessageResource {
        return new MessageResource();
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
     * Gets the automationId property value. The Automation that sent the message; null on every other kind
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
     * Gets the bouncedAt property value. When the provider first reported the message bounced
     * @return Timestamp|null
    */
    public function getBouncedAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('bouncedAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'bouncedAt'");
    }

    /**
     * Gets the broadcastId property value. The Broadcast that sent the message; null on every other kind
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
     * Gets the captured property value. True when a Test inbox took the message: it was captured and reached nobody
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
     * Gets the channel property value. The delivery channel
     * @return string|null
    */
    public function getChannel(): ?string {
        $val = $this->getBackingStore()->get('channel');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'channel'");
    }

    /**
     * Gets the clickedAt property value. When the person first clicked a link of the message; a click made by software is not one
     * @return Timestamp|null
    */
    public function getClickedAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('clickedAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'clickedAt'");
    }

    /**
     * Gets the complainedAt property value. When the provider first reported a spam complaint about the message
     * @return Timestamp|null
    */
    public function getComplainedAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('complainedAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'complainedAt'");
    }

    /**
     * Gets the contactId property value. The Contact the message is for; null when its address belongs to no Contact, and once the Contact is erased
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
     * Gets the createdAt property value. When the send was claimed, before the provider was called
     * @return DateTime|null
    */
    public function getCreatedAt(): ?DateTime {
        $val = $this->getBackingStore()->get('createdAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'createdAt'");
    }

    /**
     * Gets the deliveredAt property value. When the provider first reported the message delivered
     * @return Timestamp|null
    */
    public function getDeliveredAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('deliveredAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'deliveredAt'");
    }

    /**
     * Gets the deliveryState property value. Where the message is in its delivery
     * @return MessageDeliveryState|null
    */
    public function getDeliveryState(): ?MessageDeliveryState {
        $val = $this->getBackingStore()->get('deliveryState');
        if (is_null($val) || $val instanceof MessageDeliveryState) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'deliveryState'");
    }

    /**
     * Gets the destination property value. The normalized destination address; null when the Contact had none, and once an Erasure anonymized the message
     * @return MessageResource_destination|null
    */
    public function getDestination(): ?MessageResource_destination {
        $val = $this->getBackingStore()->get('destination');
        if (is_null($val) || $val instanceof MessageResource_destination) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'destination'");
    }

    /**
     * Gets the failure property value. What a `failed` message failed with, in the provider's or the renderer's words; null on every other delivery state
     * @return MessageResource_failure|null
    */
    public function getFailure(): ?MessageResource_failure {
        $val = $this->getBackingStore()->get('failure');
        if (is_null($val) || $val instanceof MessageResource_failure) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'failure'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'automationId' => fn(ParseNode $n) => $o->setAutomationId($n->getObjectValue([EntityId::class, 'createFromDiscriminatorValue'])),
            'bouncedAt' => fn(ParseNode $n) => $o->setBouncedAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'broadcastId' => fn(ParseNode $n) => $o->setBroadcastId($n->getObjectValue([EntityId::class, 'createFromDiscriminatorValue'])),
            'captured' => fn(ParseNode $n) => $o->setCaptured($n->getBooleanValue()),
            'channel' => fn(ParseNode $n) => $o->setChannel($n->getStringValue()),
            'clickedAt' => fn(ParseNode $n) => $o->setClickedAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'complainedAt' => fn(ParseNode $n) => $o->setComplainedAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'contactId' => fn(ParseNode $n) => $o->setContactId($n->getObjectValue([EntityId::class, 'createFromDiscriminatorValue'])),
            'createdAt' => fn(ParseNode $n) => $o->setCreatedAt($n->getDateTimeValue()),
            'deliveredAt' => fn(ParseNode $n) => $o->setDeliveredAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'deliveryState' => fn(ParseNode $n) => $o->setDeliveryState($n->getEnumValue(MessageDeliveryState::class)),
            'destination' => fn(ParseNode $n) => $o->setDestination($n->getObjectValue([MessageResource_destination::class, 'createFromDiscriminatorValue'])),
            'failure' => fn(ParseNode $n) => $o->setFailure($n->getObjectValue([MessageResource_failure::class, 'createFromDiscriminatorValue'])),
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(MessageKind::class)),
            'openedAt' => fn(ParseNode $n) => $o->setOpenedAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'sentAt' => fn(ParseNode $n) => $o->setSentAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'skippedReason' => fn(ParseNode $n) => $o->setSkippedReason($n->getEnumValue(SkippedReason::class)),
            'subject' => fn(ParseNode $n) => $o->setSubject($n->getObjectValue([MessageResource_subject::class, 'createFromDiscriminatorValue'])),
            'templateId' => fn(ParseNode $n) => $o->setTemplateId($n->getObjectValue([EntityId::class, 'createFromDiscriminatorValue'])),
            'tracked' => fn(ParseNode $n) => $o->setTracked($n->getBooleanValue()),
            'undeliveredAt' => fn(ParseNode $n) => $o->setUndeliveredAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'undeliveredCode' => fn(ParseNode $n) => $o->setUndeliveredCode($n->getObjectValue([MessageResource_undeliveredCode::class, 'createFromDiscriminatorValue'])),
            'unsubscribedAt' => fn(ParseNode $n) => $o->setUnsubscribedAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the id property value. Unique identifier
     * @return string|null
    */
    public function getId(): ?string {
        $val = $this->getBackingStore()->get('id');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'id'");
    }

    /**
     * Gets the kind property value. What asked for the message
     * @return MessageKind|null
    */
    public function getKind(): ?MessageKind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof MessageKind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the openedAt property value. When the person first opened the message; an open made by software is not one
     * @return Timestamp|null
    */
    public function getOpenedAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('openedAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'openedAt'");
    }

    /**
     * Gets the sentAt property value. When the provider accepted the message
     * @return Timestamp|null
    */
    public function getSentAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('sentAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'sentAt'");
    }

    /**
     * Gets the skippedReason property value. Why a `skipped` message was skipped; null on every other delivery state
     * @return SkippedReason|null
    */
    public function getSkippedReason(): ?SkippedReason {
        $val = $this->getBackingStore()->get('skippedReason');
        if (is_null($val) || $val instanceof SkippedReason) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'skippedReason'");
    }

    /**
     * Gets the subject property value. The subject the person received, merge tags filled; null on every Channel but email, for a message that was not sent, and once the Contact is erased
     * @return MessageResource_subject|null
    */
    public function getSubject(): ?MessageResource_subject {
        $val = $this->getBackingStore()->get('subject');
        if (is_null($val) || $val instanceof MessageResource_subject) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'subject'");
    }

    /**
     * Gets the templateId property value. The Template the send referenced
     * @return EntityId|null
    */
    public function getTemplateId(): ?EntityId {
        $val = $this->getBackingStore()->get('templateId');
        if (is_null($val) || $val instanceof EntityId) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'templateId'");
    }

    /**
     * Gets the tracked property value. Whether opens and clicks of the message are recorded. False too once its tracking was withdrawn. When false, a null `openedAt` or `clickedAt` says nothing about the person
     * @return bool|null
    */
    public function getTracked(): ?bool {
        $val = $this->getBackingStore()->get('tracked');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'tracked'");
    }

    /**
     * Gets the undeliveredAt property value. When the provider reported the message undelivered (SMS)
     * @return Timestamp|null
    */
    public function getUndeliveredAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('undeliveredAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'undeliveredAt'");
    }

    /**
     * Gets the undeliveredCode property value. The provider's error code of the undelivered report; null when it gave none
     * @return MessageResource_undeliveredCode|null
    */
    public function getUndeliveredCode(): ?MessageResource_undeliveredCode {
        $val = $this->getBackingStore()->get('undeliveredCode');
        if (is_null($val) || $val instanceof MessageResource_undeliveredCode) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'undeliveredCode'");
    }

    /**
     * Gets the unsubscribedAt property value. When the person first opted out by a link in the message
     * @return Timestamp|null
    */
    public function getUnsubscribedAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('unsubscribedAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'unsubscribedAt'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('automationId', $this->getAutomationId());
        $writer->writeObjectValue('bouncedAt', $this->getBouncedAt());
        $writer->writeObjectValue('broadcastId', $this->getBroadcastId());
        $writer->writeBooleanValue('captured', $this->getCaptured());
        $writer->writeStringValue('channel', $this->getChannel());
        $writer->writeObjectValue('clickedAt', $this->getClickedAt());
        $writer->writeObjectValue('complainedAt', $this->getComplainedAt());
        $writer->writeObjectValue('contactId', $this->getContactId());
        $writer->writeDateTimeValue('createdAt', $this->getCreatedAt());
        $writer->writeObjectValue('deliveredAt', $this->getDeliveredAt());
        $writer->writeEnumValue('deliveryState', $this->getDeliveryState());
        $writer->writeObjectValue('destination', $this->getDestination());
        $writer->writeObjectValue('failure', $this->getFailure());
        $writer->writeStringValue('id', $this->getId());
        $writer->writeEnumValue('kind', $this->getKind());
        $writer->writeObjectValue('openedAt', $this->getOpenedAt());
        $writer->writeObjectValue('sentAt', $this->getSentAt());
        $writer->writeEnumValue('skippedReason', $this->getSkippedReason());
        $writer->writeObjectValue('subject', $this->getSubject());
        $writer->writeObjectValue('templateId', $this->getTemplateId());
        $writer->writeBooleanValue('tracked', $this->getTracked());
        $writer->writeObjectValue('undeliveredAt', $this->getUndeliveredAt());
        $writer->writeObjectValue('undeliveredCode', $this->getUndeliveredCode());
        $writer->writeObjectValue('unsubscribedAt', $this->getUnsubscribedAt());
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
     * Sets the automationId property value. The Automation that sent the message; null on every other kind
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
     * Sets the bouncedAt property value. When the provider first reported the message bounced
     * @param Timestamp|null $value Value to set for the bouncedAt property.
    */
    public function setBouncedAt(?Timestamp $value): void {
        $this->getBackingStore()->set('bouncedAt', $value);
    }

    /**
     * Sets the broadcastId property value. The Broadcast that sent the message; null on every other kind
     * @param EntityId|null $value Value to set for the broadcastId property.
    */
    public function setBroadcastId(?EntityId $value): void {
        $this->getBackingStore()->set('broadcastId', $value);
    }

    /**
     * Sets the captured property value. True when a Test inbox took the message: it was captured and reached nobody
     * @param bool|null $value Value to set for the captured property.
    */
    public function setCaptured(?bool $value): void {
        $this->getBackingStore()->set('captured', $value);
    }

    /**
     * Sets the channel property value. The delivery channel
     * @param string|null $value Value to set for the channel property.
    */
    public function setChannel(?string $value): void {
        $this->getBackingStore()->set('channel', $value);
    }

    /**
     * Sets the clickedAt property value. When the person first clicked a link of the message; a click made by software is not one
     * @param Timestamp|null $value Value to set for the clickedAt property.
    */
    public function setClickedAt(?Timestamp $value): void {
        $this->getBackingStore()->set('clickedAt', $value);
    }

    /**
     * Sets the complainedAt property value. When the provider first reported a spam complaint about the message
     * @param Timestamp|null $value Value to set for the complainedAt property.
    */
    public function setComplainedAt(?Timestamp $value): void {
        $this->getBackingStore()->set('complainedAt', $value);
    }

    /**
     * Sets the contactId property value. The Contact the message is for; null when its address belongs to no Contact, and once the Contact is erased
     * @param EntityId|null $value Value to set for the contactId property.
    */
    public function setContactId(?EntityId $value): void {
        $this->getBackingStore()->set('contactId', $value);
    }

    /**
     * Sets the createdAt property value. When the send was claimed, before the provider was called
     * @param DateTime|null $value Value to set for the createdAt property.
    */
    public function setCreatedAt(?DateTime $value): void {
        $this->getBackingStore()->set('createdAt', $value);
    }

    /**
     * Sets the deliveredAt property value. When the provider first reported the message delivered
     * @param Timestamp|null $value Value to set for the deliveredAt property.
    */
    public function setDeliveredAt(?Timestamp $value): void {
        $this->getBackingStore()->set('deliveredAt', $value);
    }

    /**
     * Sets the deliveryState property value. Where the message is in its delivery
     * @param MessageDeliveryState|null $value Value to set for the deliveryState property.
    */
    public function setDeliveryState(?MessageDeliveryState $value): void {
        $this->getBackingStore()->set('deliveryState', $value);
    }

    /**
     * Sets the destination property value. The normalized destination address; null when the Contact had none, and once an Erasure anonymized the message
     * @param MessageResource_destination|null $value Value to set for the destination property.
    */
    public function setDestination(?MessageResource_destination $value): void {
        $this->getBackingStore()->set('destination', $value);
    }

    /**
     * Sets the failure property value. What a `failed` message failed with, in the provider's or the renderer's words; null on every other delivery state
     * @param MessageResource_failure|null $value Value to set for the failure property.
    */
    public function setFailure(?MessageResource_failure $value): void {
        $this->getBackingStore()->set('failure', $value);
    }

    /**
     * Sets the id property value. Unique identifier
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the kind property value. What asked for the message
     * @param MessageKind|null $value Value to set for the kind property.
    */
    public function setKind(?MessageKind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the openedAt property value. When the person first opened the message; an open made by software is not one
     * @param Timestamp|null $value Value to set for the openedAt property.
    */
    public function setOpenedAt(?Timestamp $value): void {
        $this->getBackingStore()->set('openedAt', $value);
    }

    /**
     * Sets the sentAt property value. When the provider accepted the message
     * @param Timestamp|null $value Value to set for the sentAt property.
    */
    public function setSentAt(?Timestamp $value): void {
        $this->getBackingStore()->set('sentAt', $value);
    }

    /**
     * Sets the skippedReason property value. Why a `skipped` message was skipped; null on every other delivery state
     * @param SkippedReason|null $value Value to set for the skippedReason property.
    */
    public function setSkippedReason(?SkippedReason $value): void {
        $this->getBackingStore()->set('skippedReason', $value);
    }

    /**
     * Sets the subject property value. The subject the person received, merge tags filled; null on every Channel but email, for a message that was not sent, and once the Contact is erased
     * @param MessageResource_subject|null $value Value to set for the subject property.
    */
    public function setSubject(?MessageResource_subject $value): void {
        $this->getBackingStore()->set('subject', $value);
    }

    /**
     * Sets the templateId property value. The Template the send referenced
     * @param EntityId|null $value Value to set for the templateId property.
    */
    public function setTemplateId(?EntityId $value): void {
        $this->getBackingStore()->set('templateId', $value);
    }

    /**
     * Sets the tracked property value. Whether opens and clicks of the message are recorded. False too once its tracking was withdrawn. When false, a null `openedAt` or `clickedAt` says nothing about the person
     * @param bool|null $value Value to set for the tracked property.
    */
    public function setTracked(?bool $value): void {
        $this->getBackingStore()->set('tracked', $value);
    }

    /**
     * Sets the undeliveredAt property value. When the provider reported the message undelivered (SMS)
     * @param Timestamp|null $value Value to set for the undeliveredAt property.
    */
    public function setUndeliveredAt(?Timestamp $value): void {
        $this->getBackingStore()->set('undeliveredAt', $value);
    }

    /**
     * Sets the undeliveredCode property value. The provider's error code of the undelivered report; null when it gave none
     * @param MessageResource_undeliveredCode|null $value Value to set for the undeliveredCode property.
    */
    public function setUndeliveredCode(?MessageResource_undeliveredCode $value): void {
        $this->getBackingStore()->set('undeliveredCode', $value);
    }

    /**
     * Sets the unsubscribedAt property value. When the person first opted out by a link in the message
     * @param Timestamp|null $value Value to set for the unsubscribedAt property.
    */
    public function setUnsubscribedAt(?Timestamp $value): void {
        $this->getBackingStore()->set('unsubscribedAt', $value);
    }

}
