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
 * The answer to recording an Engagement tracking consent: what became of the observation and the consent that stands after it, with the id the consent is read by
*/
class RecordedEngagementTrackingConsent implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new RecordedEngagementTrackingConsent and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return RecordedEngagementTrackingConsent
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): RecordedEngagementTrackingConsent {
        return new RecordedEngagementTrackingConsent();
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
     * Gets the consent property value. The Destination's consent after the observation
     * @return EngagementTrackingConsent|null
    */
    public function getConsent(): ?EngagementTrackingConsent {
        $val = $this->getBackingStore()->get('consent');
        if (is_null($val) || $val instanceof EngagementTrackingConsent) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'consent'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'consent' => fn(ParseNode $n) => $o->setConsent($n->getObjectValue([EngagementTrackingConsent::class, 'createFromDiscriminatorValue'])),
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'outcome' => fn(ParseNode $n) => $o->setOutcome($n->getEnumValue(EngagementTrackingOutcome::class)),
        ];
    }

    /**
     * Gets the id property value. The id of the consent that stands, read at the `Location` of the answer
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
     * Gets the outcome property value. Whether the observation set the consent
     * @return EngagementTrackingOutcome|null
    */
    public function getOutcome(): ?EngagementTrackingOutcome {
        $val = $this->getBackingStore()->get('outcome');
        if (is_null($val) || $val instanceof EngagementTrackingOutcome) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'outcome'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('consent', $this->getConsent());
        $writer->writeStringValue('id', $this->getId());
        $writer->writeEnumValue('outcome', $this->getOutcome());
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
     * Sets the consent property value. The Destination's consent after the observation
     * @param EngagementTrackingConsent|null $value Value to set for the consent property.
    */
    public function setConsent(?EngagementTrackingConsent $value): void {
        $this->getBackingStore()->set('consent', $value);
    }

    /**
     * Sets the id property value. The id of the consent that stands, read at the `Location` of the answer
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the outcome property value. Whether the observation set the consent
     * @param EngagementTrackingOutcome|null $value Value to set for the outcome property.
    */
    public function setOutcome(?EngagementTrackingOutcome $value): void {
        $this->getBackingStore()->set('outcome', $value);
    }

}
