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
 * The data sent to a receiver of needs_attention.opened or needs_attention.resolved.
*/
class AttentionWebhookData implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new AttentionWebhookData and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return AttentionWebhookData
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): AttentionWebhookData {
        return new AttentionWebhookData();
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
     * Gets the bounces property value. The hard bounces, the messages sent and the Recipients left of a Broadcast held for its bounces, as they stood when the item opened; null on any other item and on needs_attention.resolved.
     * @return AttentionBounces|null
    */
    public function getBounces(): ?AttentionBounces {
        $val = $this->getBackingStore()->get('bounces');
        if (is_null($val) || $val instanceof AttentionBounces) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'bounces'");
    }

    /**
     * Gets the object property value. The object property
     * @return AttentionWebhookData_object|null
    */
    public function getEscapedObject(): ?AttentionWebhookData_object {
        $val = $this->getBackingStore()->get('escapedObject');
        if (is_null($val) || $val instanceof AttentionWebhookData_object) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'escapedObject'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'bounces' => fn(ParseNode $n) => $o->setBounces($n->getObjectValue([AttentionBounces::class, 'createFromDiscriminatorValue'])),
            'object' => fn(ParseNode $n) => $o->setEscapedObject($n->getObjectValue([AttentionWebhookData_object::class, 'createFromDiscriminatorValue'])),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getStringValue()),
            'resolvedAt' => fn(ParseNode $n) => $o->setResolvedAt($n->getObjectValue([Timestamp::class, 'createFromDiscriminatorValue'])),
            'startedAt' => fn(ParseNode $n) => $o->setStartedAt($n->getDateTimeValue()),
        ];
    }

    /**
     * Gets the kind property value. The kind, an open enum (ADR 0345): `AttentionWebhookKind` lists the kinds known today, and a later release may add one, so a receiver accepts a string it does not know and ignores it. It is a plain string, as the generators ogen and Kiota cannot take `anyOf` of a string and its enum.
     * @return string|null
    */
    public function getKind(): ?string {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the resolvedAt property value. When the observer first found the item clear; null on needs_attention.opened.
     * @return Timestamp|null
    */
    public function getResolvedAt(): ?Timestamp {
        $val = $this->getBackingStore()->get('resolvedAt');
        if (is_null($val) || $val instanceof Timestamp) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'resolvedAt'");
    }

    /**
     * Gets the startedAt property value. When the source became blocked, or when first observed blocked if the source has no start time.
     * @return DateTime|null
    */
    public function getStartedAt(): ?DateTime {
        $val = $this->getBackingStore()->get('startedAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'startedAt'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('bounces', $this->getBounces());
        $writer->writeObjectValue('object', $this->getEscapedObject());
        $writer->writeStringValue('kind', $this->getKind());
        $writer->writeObjectValue('resolvedAt', $this->getResolvedAt());
        $writer->writeDateTimeValue('startedAt', $this->getStartedAt());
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
     * Sets the bounces property value. The hard bounces, the messages sent and the Recipients left of a Broadcast held for its bounces, as they stood when the item opened; null on any other item and on needs_attention.resolved.
     * @param AttentionBounces|null $value Value to set for the bounces property.
    */
    public function setBounces(?AttentionBounces $value): void {
        $this->getBackingStore()->set('bounces', $value);
    }

    /**
     * Sets the object property value. The object property
     * @param AttentionWebhookData_object|null $value Value to set for the object property.
    */
    public function setEscapedObject(?AttentionWebhookData_object $value): void {
        $this->getBackingStore()->set('escapedObject', $value);
    }

    /**
     * Sets the kind property value. The kind, an open enum (ADR 0345): `AttentionWebhookKind` lists the kinds known today, and a later release may add one, so a receiver accepts a string it does not know and ignores it. It is a plain string, as the generators ogen and Kiota cannot take `anyOf` of a string and its enum.
     * @param string|null $value Value to set for the kind property.
    */
    public function setKind(?string $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the resolvedAt property value. When the observer first found the item clear; null on needs_attention.opened.
     * @param Timestamp|null $value Value to set for the resolvedAt property.
    */
    public function setResolvedAt(?Timestamp $value): void {
        $this->getBackingStore()->set('resolvedAt', $value);
    }

    /**
     * Sets the startedAt property value. When the source became blocked, or when first observed blocked if the source has no start time.
     * @param DateTime|null $value Value to set for the startedAt property.
    */
    public function setStartedAt(?DateTime $value): void {
        $this->getBackingStore()->set('startedAt', $value);
    }

}
