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
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

/**
 * Safe processing details for a verified Business event delivery.
*/
class StoreOrderEvent implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new StoreOrderEvent and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return StoreOrderEvent
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): StoreOrderEvent {
        return new StoreOrderEvent();
    }

    /**
     * Gets the acknowledgedAt property value. When a Member acknowledged this Conflict; only a conflicting delivery has it.
     * @return DateTime|null
    */
    public function getAcknowledgedAt(): ?DateTime {
        $val = $this->getBackingStore()->get('acknowledgedAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'acknowledgedAt'");
    }

    /**
     * Gets the acknowledgedBy property value. The User id of the Member who acknowledged this Conflict; absent once that User is erased.
     * @return string|null
    */
    public function getAcknowledgedBy(): ?string {
        $val = $this->getBackingStore()->get('acknowledgedBy');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'acknowledgedBy'");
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
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'acknowledgedAt' => fn(ParseNode $n) => $o->setAcknowledgedAt($n->getDateTimeValue()),
            'acknowledgedBy' => fn(ParseNode $n) => $o->setAcknowledgedBy($n->getStringValue()),
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'kind' => fn(ParseNode $n) => $o->setKind($n->getStringValue()),
            'operations' => fn(ParseNode $n) => $o->setOperations($n->getCollectionOfObjectValues([BusinessOperation::class, 'createFromDiscriminatorValue'])),
            'outcome' => fn(ParseNode $n) => $o->setOutcome($n->getEnumValue(StoreOrderEventOutcome::class)),
            'receivedAt' => fn(ParseNode $n) => $o->setReceivedAt($n->getDateTimeValue()),
        ];
    }

    /**
     * Gets the id property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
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
     * Gets the kind property value. The kind property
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
     * Gets the operations property value. The operations property
     * @return array<BusinessOperation>|null
    */
    public function getOperations(): ?array {
        $val = $this->getBackingStore()->get('operations');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, BusinessOperation::class);
            /** @var array<BusinessOperation>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'operations'");
    }

    /**
     * Gets the outcome property value. Outcome of one verified store order delivery.
     * @return StoreOrderEventOutcome|null
    */
    public function getOutcome(): ?StoreOrderEventOutcome {
        $val = $this->getBackingStore()->get('outcome');
        if (is_null($val) || $val instanceof StoreOrderEventOutcome) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'outcome'");
    }

    /**
     * Gets the receivedAt property value. The receivedAt property
     * @return DateTime|null
    */
    public function getReceivedAt(): ?DateTime {
        $val = $this->getBackingStore()->get('receivedAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'receivedAt'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeDateTimeValue('acknowledgedAt', $this->getAcknowledgedAt());
        $writer->writeStringValue('acknowledgedBy', $this->getAcknowledgedBy());
        $writer->writeStringValue('id', $this->getId());
        $writer->writeStringValue('kind', $this->getKind());
        $writer->writeCollectionOfObjectValues('operations', $this->getOperations());
        $writer->writeEnumValue('outcome', $this->getOutcome());
        $writer->writeDateTimeValue('receivedAt', $this->getReceivedAt());
        $writer->writeAdditionalData($this->getAdditionalData());
    }

    /**
     * Sets the acknowledgedAt property value. When a Member acknowledged this Conflict; only a conflicting delivery has it.
     * @param DateTime|null $value Value to set for the acknowledgedAt property.
    */
    public function setAcknowledgedAt(?DateTime $value): void {
        $this->getBackingStore()->set('acknowledgedAt', $value);
    }

    /**
     * Sets the acknowledgedBy property value. The User id of the Member who acknowledged this Conflict; absent once that User is erased.
     * @param string|null $value Value to set for the acknowledgedBy property.
    */
    public function setAcknowledgedBy(?string $value): void {
        $this->getBackingStore()->set('acknowledgedBy', $value);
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
     * Sets the id property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the kind property value. The kind property
     * @param string|null $value Value to set for the kind property.
    */
    public function setKind(?string $value): void {
        $this->getBackingStore()->set('kind', $value);
    }

    /**
     * Sets the operations property value. The operations property
     * @param array<BusinessOperation>|null $value Value to set for the operations property.
    */
    public function setOperations(?array $value): void {
        $this->getBackingStore()->set('operations', $value);
    }

    /**
     * Sets the outcome property value. Outcome of one verified store order delivery.
     * @param StoreOrderEventOutcome|null $value Value to set for the outcome property.
    */
    public function setOutcome(?StoreOrderEventOutcome $value): void {
        $this->getBackingStore()->set('outcome', $value);
    }

    /**
     * Sets the receivedAt property value. The receivedAt property
     * @param DateTime|null $value Value to set for the receivedAt property.
    */
    public function setReceivedAt(?DateTime $value): void {
        $this->getBackingStore()->set('receivedAt', $value);
    }

}
