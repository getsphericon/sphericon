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
 * The figures behind a warning; each is present for the warnings it is about
*/
class ReviewWarningFigures implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new ReviewWarningFigures and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return ReviewWarningFigures
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): ReviewWarningFigures {
        return new ReviewWarningFigures();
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
     * Gets the busiestDay property value. The most messages the sending domain sent in one day over the last 90 days, in the workspace's time zone, test sends left out; zero without history (`volume_jump`)
     * @return int|null
    */
    public function getBusiestDay(): ?int {
        $val = $this->getBackingStore()->get('busiestDay');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'busiestDay'");
    }

    /**
     * The deserialization information for the current model
     * @return array<string, callable(ParseNode): void>
    */
    public function getFieldDeserializers(): array {
        $o = $this;
        return  [
            'busiestDay' => fn(ParseNode $n) => $o->setBusiestDay($n->getIntegerValue()),
            'finishesAt' => fn(ParseNode $n) => $o->setFinishesAt($n->getDateTimeValue()),
            'perDay' => fn(ParseNode $n) => $o->setPerDay($n->getIntegerValue()),
            'recipients' => fn(ParseNode $n) => $o->setRecipients($n->getIntegerValue()),
            'sendingDomain' => fn(ParseNode $n) => $o->setSendingDomain($n->getStringValue()),
        ];
    }

    /**
     * Gets the finishesAt property value. When the send cap would have let the broadcast out in full (`send_cap`)
     * @return DateTime|null
    */
    public function getFinishesAt(): ?DateTime {
        $val = $this->getBackingStore()->get('finishesAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'finishesAt'");
    }

    /**
     * Gets the perDay property value. The messages per 24 hours the send cap lets out (`send_cap`)
     * @return int|null
    */
    public function getPerDay(): ?int {
        $val = $this->getBackingStore()->get('perDay');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'perDay'");
    }

    /**
     * Gets the recipients property value. The recipients the broadcast would take now (`send_cap`, `volume_jump`)
     * @return int|null
    */
    public function getRecipients(): ?int {
        $val = $this->getBackingStore()->get('recipients');
        if (is_null($val) || is_int($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'recipients'");
    }

    /**
     * Gets the sendingDomain property value. The sending domain the broadcast goes out from (`volume_jump`)
     * @return string|null
    */
    public function getSendingDomain(): ?string {
        $val = $this->getBackingStore()->get('sendingDomain');
        if (is_null($val) || is_string($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'sendingDomain'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeIntegerValue('busiestDay', $this->getBusiestDay());
        $writer->writeDateTimeValue('finishesAt', $this->getFinishesAt());
        $writer->writeIntegerValue('perDay', $this->getPerDay());
        $writer->writeIntegerValue('recipients', $this->getRecipients());
        $writer->writeStringValue('sendingDomain', $this->getSendingDomain());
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
     * Sets the busiestDay property value. The most messages the sending domain sent in one day over the last 90 days, in the workspace's time zone, test sends left out; zero without history (`volume_jump`)
     * @param int|null $value Value to set for the busiestDay property.
    */
    public function setBusiestDay(?int $value): void {
        $this->getBackingStore()->set('busiestDay', $value);
    }

    /**
     * Sets the finishesAt property value. When the send cap would have let the broadcast out in full (`send_cap`)
     * @param DateTime|null $value Value to set for the finishesAt property.
    */
    public function setFinishesAt(?DateTime $value): void {
        $this->getBackingStore()->set('finishesAt', $value);
    }

    /**
     * Sets the perDay property value. The messages per 24 hours the send cap lets out (`send_cap`)
     * @param int|null $value Value to set for the perDay property.
    */
    public function setPerDay(?int $value): void {
        $this->getBackingStore()->set('perDay', $value);
    }

    /**
     * Sets the recipients property value. The recipients the broadcast would take now (`send_cap`, `volume_jump`)
     * @param int|null $value Value to set for the recipients property.
    */
    public function setRecipients(?int $value): void {
        $this->getBackingStore()->set('recipients', $value);
    }

    /**
     * Sets the sendingDomain property value. The sending domain the broadcast goes out from (`volume_jump`)
     * @param string|null $value Value to set for the sendingDomain property.
    */
    public function setSendingDomain(?string $value): void {
        $this->getBackingStore()->set('sendingDomain', $value);
    }

}
