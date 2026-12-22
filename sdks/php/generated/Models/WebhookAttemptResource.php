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
 * One request the app made to a Webhook endpoint, kept for 30 days (ADR 0345).
*/
class WebhookAttemptResource implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new WebhookAttemptResource and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return WebhookAttemptResource
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): WebhookAttemptResource {
        return new WebhookAttemptResource();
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
     * Gets the createdAt property value. When the request was made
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
     * Gets the deliveryId property value. The delivery's `webhook-id`, shared by every attempt at the same delivery
     * @return string|null
    */
    public function getDeliveryId(): ?string {
        $val = $this->getBackingStore()->get('deliveryId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'deliveryId'");
    }

    /**
     * Gets the eventType property value. The type of the event the request carried
     * @return string|null
    */
    public function getEventType(): ?string {
        $val = $this->getBackingStore()->get('eventType');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'eventType'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'createdAt' => fn(ParseNode $n) => $o->setCreatedAt($n->getDateTimeValue()),
            'deliveryId' => fn(ParseNode $n) => $o->setDeliveryId($n->getStringValue()),
            'eventType' => fn(ParseNode $n) => $o->setEventType($n->getStringValue()),
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(WebhookErrorKind::class)),
            'origin' => fn(ParseNode $n) => $o->setOrigin($n->getEnumValue(WebhookAttemptOrigin::class)),
            'outcome' => fn(ParseNode $n) => $o->setOutcome($n->getEnumValue(WebhookAttemptOutcome::class)),
            'status' => fn(ParseNode $n) => $o->setStatus($n->getIntegerValue()),
            'webhookId' => fn(ParseNode $n) => $o->setWebhookId($n->getStringValue()),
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
     * Gets the kind property value. Why the request failed; absent when it was delivered
     * @return WebhookErrorKind|null
    */
    public function getKind(): ?WebhookErrorKind {
        $val = $this->getBackingStore()->get('kind');
        if (is_null($val) || $val instanceof WebhookErrorKind) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'kind'");
    }

    /**
     * Gets the origin property value. How the attempt was made
     * @return WebhookAttemptOrigin|null
    */
    public function getOrigin(): ?WebhookAttemptOrigin {
        $val = $this->getBackingStore()->get('origin');
        if (is_null($val) || $val instanceof WebhookAttemptOrigin) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'origin'");
    }

    /**
     * Gets the outcome property value. `delivered` when the receiver answered 2xx, `failed` otherwise
     * @return WebhookAttemptOutcome|null
    */
    public function getOutcome(): ?WebhookAttemptOutcome {
        $val = $this->getBackingStore()->get('outcome');
        if (is_null($val) || $val instanceof WebhookAttemptOutcome) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'outcome'");
    }

    /**
     * Gets the status property value. The HTTP status the receiver answered, when it answered
     * @return int|null
    */
    public function getStatus(): ?int {
        $val = $this->getBackingStore()->get('status');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'status'");
    }

    /**
     * Gets the webhookId property value. The Webhook endpoint the request was made to
     * @return string|null
    */
    public function getWebhookId(): ?string {
        $val = $this->getBackingStore()->get('webhookId');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'webhookId'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeDateTimeValue('createdAt', $this->getCreatedAt());
        $writer->writeStringValue('deliveryId', $this->getDeliveryId());
        $writer->writeStringValue('eventType', $this->getEventType());
        $writer->writeStringValue('id', $this->getId());
        $writer->writeEnumValue('kind', $this->getKind());
        $writer->writeEnumValue('origin', $this->getOrigin());
        $writer->writeEnumValue('outcome', $this->getOutcome());
        $writer->writeIntegerValue('status', $this->getStatus());
        $writer->writeStringValue('webhookId', $this->getWebhookId());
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
     * Sets the createdAt property value. When the request was made
     * @param DateTime|null $value Value to set for the createdAt property.
    */
    public function setCreatedAt(?DateTime $value): void {
        $this->getBackingStore()->set('createdAt', $value);
    }

    /**
     * Sets the deliveryId property value. The delivery's `webhook-id`, shared by every attempt at the same delivery
     * @param string|null $value Value to set for the deliveryId property.
    */
    public function setDeliveryId(?string $value): void {
        $this->getBackingStore()->set('deliveryId', $value);
    }

    /**
     * Sets the eventType property value. The type of the event the request carried
     * @param string|null $value Value to set for the eventType property.
    */
    public function setEventType(?string $value): void {
        $this->getBackingStore()->set('eventType', $value);
    }

    /**
     * Sets the id property value. Unique identifier
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the kind property value. Why the request failed; absent when it was delivered
     * @param WebhookErrorKind|null $value Value to set for the kind property.
    */
    public function setKind(?WebhookErrorKind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the origin property value. How the attempt was made
     * @param WebhookAttemptOrigin|null $value Value to set for the origin property.
    */
    public function setOrigin(?WebhookAttemptOrigin $value): void {
        $this->getBackingStore()->set('origin', $value);
    }

    /**
     * Sets the outcome property value. `delivered` when the receiver answered 2xx, `failed` otherwise
     * @param WebhookAttemptOutcome|null $value Value to set for the outcome property.
    */
    public function setOutcome(?WebhookAttemptOutcome $value): void {
        $this->getBackingStore()->set('outcome', $value);
    }

    /**
     * Sets the status property value. The HTTP status the receiver answered, when it answered
     * @param int|null $value Value to set for the status property.
    */
    public function setStatus(?int $value): void {
        $this->getBackingStore()->set('status', $value);
    }

    /**
     * Sets the webhookId property value. The Webhook endpoint the request was made to
     * @param string|null $value Value to set for the webhookId property.
    */
    public function setWebhookId(?string $value): void {
        $this->getBackingStore()->set('webhookId', $value);
    }

}
