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
 * One email the Workspace sent or tried to send: the record of a transactional send, which`POST /emails` answers and `GET /messages/{messageId}` reads again. Its `deliveryState` moves as the deliverydoes: `pending`, then `sent`, then `delivered` or `bounced`.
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
     * Gets the destination property value. The normalized destination address; null once an Erasure anonymized the message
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
            'bouncedAt' => fn(ParseNode $n) => $o->setBouncedAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'channel' => fn(ParseNode $n) => $o->setChannel($n->getStringValue()),
            'createdAt' => fn(ParseNode $n) => $o->setCreatedAt($n->getDateTimeValue()),
            'deliveredAt' => fn(ParseNode $n) => $o->setDeliveredAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'deliveryState' => fn(ParseNode $n) => $o->setDeliveryState($n->getEnumValue(MessageDeliveryState::class)),
            'destination' => fn(ParseNode $n) => $o->setDestination($n->getObjectValue([MessageResource_destination::class, 'createFromDiscriminatorValue'])),
            'failure' => fn(ParseNode $n) => $o->setFailure($n->getObjectValue([MessageResource_failure::class, 'createFromDiscriminatorValue'])),
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'sentAt' => fn(ParseNode $n) => $o->setSentAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'skippedReason' => fn(ParseNode $n) => $o->setSkippedReason($n->getEnumValue(SkippedReason::class)),
            'templateId' => fn(ParseNode $n) => $o->setTemplateId($n->getObjectValue([EntityId::class, 'createFromDiscriminatorValue'])),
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
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('bouncedAt', $this->getBouncedAt());
        $writer->writeStringValue('channel', $this->getChannel());
        $writer->writeDateTimeValue('createdAt', $this->getCreatedAt());
        $writer->writeObjectValue('deliveredAt', $this->getDeliveredAt());
        $writer->writeEnumValue('deliveryState', $this->getDeliveryState());
        $writer->writeObjectValue('destination', $this->getDestination());
        $writer->writeObjectValue('failure', $this->getFailure());
        $writer->writeStringValue('id', $this->getId());
        $writer->writeObjectValue('sentAt', $this->getSentAt());
        $writer->writeEnumValue('skippedReason', $this->getSkippedReason());
        $writer->writeObjectValue('templateId', $this->getTemplateId());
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
     * Sets the channel property value. The delivery channel
     * @param string|null $value Value to set for the channel property.
    */
    public function setChannel(?string $value): void {
        $this->getBackingStore()->set('channel', $value);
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
     * Sets the destination property value. The normalized destination address; null once an Erasure anonymized the message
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
     * Sets the templateId property value. The Template the send referenced
     * @param EntityId|null $value Value to set for the templateId property.
    */
    public function setTemplateId(?EntityId $value): void {
        $this->getBackingStore()->set('templateId', $value);
    }

}
