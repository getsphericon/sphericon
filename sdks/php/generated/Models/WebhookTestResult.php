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
 * What the receiver answered to a test delivery. The endpoint's failure state is not touched.
*/
class WebhookTestResult implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new WebhookTestResult and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return WebhookTestResult
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): WebhookTestResult {
        return new WebhookTestResult();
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
     * Gets the delivered property value. Whether the receiver answered 2xx
     * @return bool|null
    */
    public function getDelivered(): ?bool {
        $val = $this->getBackingStore()->get('delivered');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'delivered'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'delivered' => fn(ParseNode $n) => $o->setDelivered($n->getBooleanValue()),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getEnumValue(WebhookErrorKind::class)),
            'status' => fn(ParseNode $n) => $o->setStatus($n->getIntegerValue()),
        ];
    }

    /**
     * Gets the kind property value. Why the delivery failed; absent when delivered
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
     * Gets the status property value. HTTP status the receiver answered, when it answered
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
        $writer->writeBooleanValue('delivered', $this->getDelivered());
        $writer->writeEnumValue('kind', $this->getKind());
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
     * Sets the delivered property value. Whether the receiver answered 2xx
     * @param bool|null $value Value to set for the delivered property.
    */
    public function setDelivered(?bool $value): void {
        $this->getBackingStore()->set('delivered', $value);
    }

    /**
     * Sets the kind property value. Why the delivery failed; absent when delivered
     * @param WebhookErrorKind|null $value Value to set for the kind property.
    */
    public function setKind(?WebhookErrorKind $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the status property value. HTTP status the receiver answered, when it answered
     * @param int|null $value Value to set for the status property.
    */
    public function setStatus(?int $value): void {
        $this->getBackingStore()->set('status', $value);
    }

}
