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
 * The failure state of an endpoint that is currently failing; absent while it is healthy.
*/
class WebhookFailure implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new WebhookFailure and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return WebhookFailure
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): WebhookFailure {
        return new WebhookFailure();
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
     * Gets the consecutiveFailures property value. Deliveries that failed in a row
     * @return int|null
    */
    public function getConsecutiveFailures(): ?int {
        $val = $this->getBackingStore()->get('consecutiveFailures');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'consecutiveFailures'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'consecutiveFailures' => fn(ParseNode $n) => $o->setConsecutiveFailures($n->getIntegerValue()),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(WebhookErrorKind::class)),
            'lastFailureAt' => fn(ParseNode $n) => $o->setLastFailureAt($n->getDateTimeValue()),
            'since' => fn(ParseNode $n) => $o->setSince($n->getDateTimeValue()),
            'status' => fn(ParseNode $n) => $o->setStatus($n->getIntegerValue()),
        ];
    }

    /**
     * Gets the kind property value. Kind of the latest failure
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
     * Gets the lastFailureAt property value. When the latest delivery failed
     * @return DateTime|null
    */
    public function getLastFailureAt(): ?DateTime {
        $val = $this->getBackingStore()->get('lastFailureAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'lastFailureAt'");
    }

    /**
     * Gets the since property value. When the current run of failures began
     * @return DateTime|null
    */
    public function getSince(): ?DateTime {
        $val = $this->getBackingStore()->get('since');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'since'");
    }

    /**
     * Gets the status property value. HTTP status of the latest failure; present only for kind `http_status`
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
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeIntegerValue('consecutiveFailures', $this->getConsecutiveFailures());
        $writer->writeEnumValue('kind', $this->getKind());
        $writer->writeDateTimeValue('lastFailureAt', $this->getLastFailureAt());
        $writer->writeDateTimeValue('since', $this->getSince());
        $writer->writeIntegerValue('status', $this->getStatus());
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
     * Sets the consecutiveFailures property value. Deliveries that failed in a row
     * @param int|null $value Value to set for the consecutiveFailures property.
    */
    public function setConsecutiveFailures(?int $value): void {
        $this->getBackingStore()->set('consecutiveFailures', $value);
    }

    /**
     * Sets the kind property value. Kind of the latest failure
     * @param WebhookErrorKind|null $value Value to set for the kind property.
    */
    public function setKind(?WebhookErrorKind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the lastFailureAt property value. When the latest delivery failed
     * @param DateTime|null $value Value to set for the lastFailureAt property.
    */
    public function setLastFailureAt(?DateTime $value): void {
        $this->getBackingStore()->set('lastFailureAt', $value);
    }

    /**
     * Sets the since property value. When the current run of failures began
     * @param DateTime|null $value Value to set for the since property.
    */
    public function setSince(?DateTime $value): void {
        $this->getBackingStore()->set('since', $value);
    }

    /**
     * Sets the status property value. HTTP status of the latest failure; present only for kind `http_status`
     * @param int|null $value Value to set for the status property.
    */
    public function setStatus(?int $value): void {
        $this->getBackingStore()->set('status', $value);
    }

}
