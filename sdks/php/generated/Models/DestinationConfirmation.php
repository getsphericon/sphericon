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
 * The Confirmation a Destination holds (ADR 0077): when and how it consented, with the evidence an imported one carries
*/
class DestinationConfirmation implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new DestinationConfirmation and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return DestinationConfirmation
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): DestinationConfirmation {
        return new DestinationConfirmation();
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
     * Gets the brand property value. The brand the person agreed to hear from, as an import or the API brought it; null when the Confirmation carries no evidence
     * @return DestinationConfirmation_brand|null
    */
    public function getBrand(): ?DestinationConfirmation_brand {
        $val = $this->getBackingStore()->get('brand');
        if (is_null($val) || $val instanceof DestinationConfirmation_brand) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'brand'");
    }

    /**
     * Gets the captured property value. Whether it was given through a link of a Captured message: it then counts only for sends that a Test inbox captures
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
     * Gets the confirmedAt property value. When the person consented
     * @return DateTime|null
    */
    public function getConfirmedAt(): ?DateTime {
        $val = $this->getBackingStore()->get('confirmedAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'confirmedAt'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'brand' => fn(ParseNode $n) => $o->setBrand($n->getObjectValue([DestinationConfirmation_brand::class, 'createFromDiscriminatorValue'])),
            'captured' => fn(ParseNode $n) => $o->setCaptured($n->getBooleanValue()),
            'confirmedAt' => fn(ParseNode $n) => $o->setConfirmedAt($n->getDateTimeValue()),
            'provenance' => fn(ParseNode $n) => $o->setProvenance($n->getEnumValue(ConfirmationProvenance::class)),
            'source' => fn(ParseNode $n) => $o->setSource($n->getObjectValue([DestinationConfirmation_source::class, 'createFromDiscriminatorValue'])),
            'wording' => fn(ParseNode $n) => $o->setWording($n->getObjectValue([DestinationConfirmation_wording::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the provenance property value. How the consent was obtained
     * @return ConfirmationProvenance|null
    */
    public function getProvenance(): ?ConfirmationProvenance {
        $val = $this->getBackingStore()->get('provenance');
        if (is_null($val) || $val instanceof ConfirmationProvenance) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'provenance'");
    }

    /**
     * Gets the source property value. Where the consent was collected, as an import or the API brought it; null when the Confirmation carries no evidence
     * @return DestinationConfirmation_source|null
    */
    public function getSource(): ?DestinationConfirmation_source {
        $val = $this->getBackingStore()->get('source');
        if (is_null($val) || $val instanceof DestinationConfirmation_source) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'source'");
    }

    /**
     * Gets the wording property value. The consent wording the person was shown, as an import or the API brought it; null when the Confirmation carries no evidence
     * @return DestinationConfirmation_wording|null
    */
    public function getWording(): ?DestinationConfirmation_wording {
        $val = $this->getBackingStore()->get('wording');
        if (is_null($val) || $val instanceof DestinationConfirmation_wording) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'wording'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('brand', $this->getBrand());
        $writer->writeBooleanValue('captured', $this->getCaptured());
        $writer->writeDateTimeValue('confirmedAt', $this->getConfirmedAt());
        $writer->writeEnumValue('provenance', $this->getProvenance());
        $writer->writeObjectValue('source', $this->getSource());
        $writer->writeObjectValue('wording', $this->getWording());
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
     * Sets the brand property value. The brand the person agreed to hear from, as an import or the API brought it; null when the Confirmation carries no evidence
     * @param DestinationConfirmation_brand|null $value Value to set for the brand property.
    */
    public function setBrand(?DestinationConfirmation_brand $value): void {
        $this->getBackingStore()->set('brand', $value);
    }

    /**
     * Sets the captured property value. Whether it was given through a link of a Captured message: it then counts only for sends that a Test inbox captures
     * @param bool|null $value Value to set for the captured property.
    */
    public function setCaptured(?bool $value): void {
        $this->getBackingStore()->set('captured', $value);
    }

    /**
     * Sets the confirmedAt property value. When the person consented
     * @param DateTime|null $value Value to set for the confirmedAt property.
    */
    public function setConfirmedAt(?DateTime $value): void {
        $this->getBackingStore()->set('confirmedAt', $value);
    }

    /**
     * Sets the provenance property value. How the consent was obtained
     * @param ConfirmationProvenance|null $value Value to set for the provenance property.
    */
    public function setProvenance(?ConfirmationProvenance $value): void {
        $this->getBackingStore()->set('provenance', $value);
    }

    /**
     * Sets the source property value. Where the consent was collected, as an import or the API brought it; null when the Confirmation carries no evidence
     * @param DestinationConfirmation_source|null $value Value to set for the source property.
    */
    public function setSource(?DestinationConfirmation_source $value): void {
        $this->getBackingStore()->set('source', $value);
    }

    /**
     * Sets the wording property value. The consent wording the person was shown, as an import or the API brought it; null when the Confirmation carries no evidence
     * @param DestinationConfirmation_wording|null $value Value to set for the wording property.
    */
    public function setWording(?DestinationConfirmation_wording $value): void {
        $this->getBackingStore()->set('wording', $value);
    }

}
