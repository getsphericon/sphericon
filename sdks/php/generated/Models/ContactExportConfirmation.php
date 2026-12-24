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
 * A recorded confirmation of a channel destination
*/
class ContactExportConfirmation implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new ContactExportConfirmation and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return ContactExportConfirmation
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): ContactExportConfirmation {
        return new ContactExportConfirmation();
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
     * Gets the brand property value. The brand the person agreed to hear from, on a confirmation recorded with its evidence
     * @return ContactExportConfirmation_brand|null
    */
    public function getBrand(): ?ContactExportConfirmation_brand {
        $val = $this->getBackingStore()->get('brand');
        if (is_null($val) || $val instanceof ContactExportConfirmation_brand) {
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
     * Gets the channel property value. Channel the confirmation applies to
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
     * Gets the createdAt property value. Creation timestamp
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
     * Gets the destination property value. Address the confirmation applies to
     * @return string|null
    */
    public function getDestination(): ?string {
        $val = $this->getBackingStore()->get('destination');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'destination'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'brand' => fn(ParseNode $n) => $o->setBrand($n->getObjectValue([ContactExportConfirmation_brand::class, 'createFromDiscriminatorValue'])),
            'captured' => fn(ParseNode $n) => $o->setCaptured($n->getBooleanValue()),
            'channel' => fn(ParseNode $n) => $o->setChannel($n->getStringValue()),
            'createdAt' => fn(ParseNode $n) => $o->setCreatedAt($n->getDateTimeValue()),
            'destination' => fn(ParseNode $n) => $o->setDestination($n->getStringValue()),
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'provenance' => fn(ParseNode $n) => $o->setProvenance($n->getStringValue()),
            'source' => fn(ParseNode $n) => $o->setSource($n->getObjectValue([ContactExportConfirmation_source::class, 'createFromDiscriminatorValue'])),
            'wording' => fn(ParseNode $n) => $o->setWording($n->getObjectValue([ContactExportConfirmation_wording::class, 'createFromDiscriminatorValue'])),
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
     * Gets the provenance property value. How the confirmation was obtained
     * @return string|null
    */
    public function getProvenance(): ?string {
        $val = $this->getBackingStore()->get('provenance');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'provenance'");
    }

    /**
     * Gets the source property value. Where the consent was collected, on a confirmation recorded with its evidence
     * @return ContactExportConfirmation_source|null
    */
    public function getSource(): ?ContactExportConfirmation_source {
        $val = $this->getBackingStore()->get('source');
        if (is_null($val) || $val instanceof ContactExportConfirmation_source) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'source'");
    }

    /**
     * Gets the wording property value. The consent wording the person was shown, on a confirmation recorded with its evidence
     * @return ContactExportConfirmation_wording|null
    */
    public function getWording(): ?ContactExportConfirmation_wording {
        $val = $this->getBackingStore()->get('wording');
        if (is_null($val) || $val instanceof ContactExportConfirmation_wording) {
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
        $writer->writeStringValue('channel', $this->getChannel());
        $writer->writeDateTimeValue('createdAt', $this->getCreatedAt());
        $writer->writeStringValue('destination', $this->getDestination());
        $writer->writeStringValue('id', $this->getId());
        $writer->writeStringValue('provenance', $this->getProvenance());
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
     * Sets the brand property value. The brand the person agreed to hear from, on a confirmation recorded with its evidence
     * @param ContactExportConfirmation_brand|null $value Value to set for the brand property.
    */
    public function setBrand(?ContactExportConfirmation_brand $value): void {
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
     * Sets the channel property value. Channel the confirmation applies to
     * @param string|null $value Value to set for the channel property.
    */
    public function setChannel(?string $value): void {
        $this->getBackingStore()->set('channel', $value);
    }

    /**
     * Sets the createdAt property value. Creation timestamp
     * @param DateTime|null $value Value to set for the createdAt property.
    */
    public function setCreatedAt(?DateTime $value): void {
        $this->getBackingStore()->set('createdAt', $value);
    }

    /**
     * Sets the destination property value. Address the confirmation applies to
     * @param string|null $value Value to set for the destination property.
    */
    public function setDestination(?string $value): void {
        $this->getBackingStore()->set('destination', $value);
    }

    /**
     * Sets the id property value. Unique identifier
     * @param string|null $value Value to set for the id property.
    */
    public function setId(?string $value): void {
        $this->getBackingStore()->set('id', $value);
    }

    /**
     * Sets the provenance property value. How the confirmation was obtained
     * @param string|null $value Value to set for the provenance property.
    */
    public function setProvenance(?string $value): void {
        $this->getBackingStore()->set('provenance', $value);
    }

    /**
     * Sets the source property value. Where the consent was collected, on a confirmation recorded with its evidence
     * @param ContactExportConfirmation_source|null $value Value to set for the source property.
    */
    public function setSource(?ContactExportConfirmation_source $value): void {
        $this->getBackingStore()->set('source', $value);
    }

    /**
     * Sets the wording property value. The consent wording the person was shown, on a confirmation recorded with its evidence
     * @param ContactExportConfirmation_wording|null $value Value to set for the wording property.
    */
    public function setWording(?ContactExportConfirmation_wording $value): void {
        $this->getBackingStore()->set('wording', $value);
    }

}
