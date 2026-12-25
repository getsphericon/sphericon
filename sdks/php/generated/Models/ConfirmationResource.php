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
 * A recorded consent of a destination on a Channel (ADR 0077): on `sms` a text goes only to a number that has one
*/
class ConfirmationResource implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new ConfirmationResource and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return ConfirmationResource
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): ConfirmationResource {
        return new ConfirmationResource();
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
     * Gets the brand property value. The brand the person agreed to hear from; null when the confirmation carries no evidence
     * @return ConfirmationResource_brand|null
    */
    public function getBrand(): ?ConfirmationResource_brand {
        $val = $this->getBackingStore()->get('brand');
        if (is_null($val) || $val instanceof ConfirmationResource_brand) {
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
     * Gets the channel property value. The Channel the confirmation is on
     * @return ConsentChannel|null
    */
    public function getChannel(): ?ConsentChannel {
        $val = $this->getBackingStore()->get('channel');
        if (is_null($val) || $val instanceof ConsentChannel) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'channel'");
    }

    /**
     * Gets the createdAt property value. When the consent was recorded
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
     * Gets the destination property value. Normalized destination: the phone number in E.164 on `sms`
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
            'brand' => fn(ParseNode $n) => $o->setBrand($n->getObjectValue([ConfirmationResource_brand::class, 'createFromDiscriminatorValue'])),
            'captured' => fn(ParseNode $n) => $o->setCaptured($n->getBooleanValue()),
            'channel' => fn(ParseNode $n) => $o->setChannel($n->getEnumValue(ConsentChannel::class)),
            'createdAt' => fn(ParseNode $n) => $o->setCreatedAt($n->getDateTimeValue()),
            'destination' => fn(ParseNode $n) => $o->setDestination($n->getStringValue()),
            'id' => fn(ParseNode $n) => $o->setId($n->getStringValue()),
            'provenance' => fn(ParseNode $n) => $o->setProvenance($n->getEnumValue(ConfirmationProvenance::class)),
            'source' => fn(ParseNode $n) => $o->setSource($n->getObjectValue([ConfirmationResource_source::class, 'createFromDiscriminatorValue'])),
            'wording' => fn(ParseNode $n) => $o->setWording($n->getObjectValue([ConfirmationResource_wording::class, 'createFromDiscriminatorValue'])),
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
     * Gets the source property value. Where the consent was collected; null when the confirmation carries no evidence
     * @return ConfirmationResource_source|null
    */
    public function getSource(): ?ConfirmationResource_source {
        $val = $this->getBackingStore()->get('source');
        if (is_null($val) || $val instanceof ConfirmationResource_source) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'source'");
    }

    /**
     * Gets the wording property value. The consent wording the person was shown; null when the confirmation carries no evidence
     * @return ConfirmationResource_wording|null
    */
    public function getWording(): ?ConfirmationResource_wording {
        $val = $this->getBackingStore()->get('wording');
        if (is_null($val) || $val instanceof ConfirmationResource_wording) {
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
        $writer->writeEnumValue('channel', $this->getChannel());
        $writer->writeDateTimeValue('createdAt', $this->getCreatedAt());
        $writer->writeStringValue('destination', $this->getDestination());
        $writer->writeStringValue('id', $this->getId());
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
     * Sets the brand property value. The brand the person agreed to hear from; null when the confirmation carries no evidence
     * @param ConfirmationResource_brand|null $value Value to set for the brand property.
    */
    public function setBrand(?ConfirmationResource_brand $value): void {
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
     * Sets the channel property value. The Channel the confirmation is on
     * @param ConsentChannel|null $value Value to set for the channel property.
    */
    public function setChannel(?ConsentChannel $value): void {
        $this->getBackingStore()->set('channel', $value);
    }

    /**
     * Sets the createdAt property value. When the consent was recorded
     * @param DateTime|null $value Value to set for the createdAt property.
    */
    public function setCreatedAt(?DateTime $value): void {
        $this->getBackingStore()->set('createdAt', $value);
    }

    /**
     * Sets the destination property value. Normalized destination: the phone number in E.164 on `sms`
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
     * Sets the provenance property value. How the consent was obtained
     * @param ConfirmationProvenance|null $value Value to set for the provenance property.
    */
    public function setProvenance(?ConfirmationProvenance $value): void {
        $this->getBackingStore()->set('provenance', $value);
    }

    /**
     * Sets the source property value. Where the consent was collected; null when the confirmation carries no evidence
     * @param ConfirmationResource_source|null $value Value to set for the source property.
    */
    public function setSource(?ConfirmationResource_source $value): void {
        $this->getBackingStore()->set('source', $value);
    }

    /**
     * Sets the wording property value. The consent wording the person was shown; null when the confirmation carries no evidence
     * @param ConfirmationResource_wording|null $value Value to set for the wording property.
    */
    public function setWording(?ConfirmationResource_wording $value): void {
        $this->getBackingStore()->set('wording', $value);
    }

}
