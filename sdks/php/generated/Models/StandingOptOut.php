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
 * An opt-out that stands on a Destination: the Sending source the person left, when, how, and the message it answered
*/
class StandingOptOut implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new StandingOptOut and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return StandingOptOut
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): StandingOptOut {
        return new StandingOptOut();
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
            'message' => fn(ParseNode $n) => $o->setMessage($n->getObjectValue([OptOutMessage::class, 'createFromDiscriminatorValue'])),
            'optedOutAt' => fn(ParseNode $n) => $o->setOptedOutAt($n->getDateTimeValue()),
            'returnedByCapture' => fn(ParseNode $n) => $o->setReturnedByCapture($n->getBooleanValue()),
            'sendingSource' => fn(ParseNode $n) => $o->setSendingSource($n->getObjectValue([SendingSource::class, 'createFromDiscriminatorValue'])),
            'via' => fn(ParseNode $n) => $o->setVia($n->getEnumValue(OptOutVia::class)),
        ];
    }

    /**
     * Gets the message property value. The message whose link or button the person used; null for an opt-out recorded by hand or imported, made another way, or whose message is no longer named
     * @return OptOutMessage|null
    */
    public function getMessage(): ?OptOutMessage {
        $val = $this->getBackingStore()->get('message');
        if (is_null($val) || $val instanceof OptOutMessage) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'message'");
    }

    /**
     * Gets the optedOutAt property value. When the person opted out
     * @return DateTime|null
    */
    public function getOptedOutAt(): ?DateTime {
        $val = $this->getBackingStore()->get('optedOutAt');
        if (is_null($val) || $val instanceof DateTime) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'optedOutAt'");
    }

    /**
     * Gets the returnedByCapture property value. Whether the person returned through a link of a Captured message: the opt-out then lets through only sends that a Test inbox captures, and stands for every other
     * @return bool|null
    */
    public function getReturnedByCapture(): ?bool {
        $val = $this->getBackingStore()->get('returnedByCapture');
        if (is_null($val) || is_bool($val)) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'returnedByCapture'");
    }

    /**
     * Gets the sendingSource property value. The Sending source opted out of
     * @return SendingSource|null
    */
    public function getSendingSource(): ?SendingSource {
        $val = $this->getBackingStore()->get('sendingSource');
        if (is_null($val) || $val instanceof SendingSource) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'sendingSource'");
    }

    /**
     * Gets the via property value. How the person stopped; null on an opt-out recorded before the way was kept
     * @return OptOutVia|null
    */
    public function getVia(): ?OptOutVia {
        $val = $this->getBackingStore()->get('via');
        if (is_null($val) || $val instanceof OptOutVia) {
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'via'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeObjectValue('message', $this->getMessage());
        $writer->writeDateTimeValue('optedOutAt', $this->getOptedOutAt());
        $writer->writeBooleanValue('returnedByCapture', $this->getReturnedByCapture());
        $writer->writeObjectValue('sendingSource', $this->getSendingSource());
        $writer->writeEnumValue('via', $this->getVia());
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
     * Sets the message property value. The message whose link or button the person used; null for an opt-out recorded by hand or imported, made another way, or whose message is no longer named
     * @param OptOutMessage|null $value Value to set for the message property.
    */
    public function setMessage(?OptOutMessage $value): void {
        $this->getBackingStore()->set('message', $value);
    }

    /**
     * Sets the optedOutAt property value. When the person opted out
     * @param DateTime|null $value Value to set for the optedOutAt property.
    */
    public function setOptedOutAt(?DateTime $value): void {
        $this->getBackingStore()->set('optedOutAt', $value);
    }

    /**
     * Sets the returnedByCapture property value. Whether the person returned through a link of a Captured message: the opt-out then lets through only sends that a Test inbox captures, and stands for every other
     * @param bool|null $value Value to set for the returnedByCapture property.
    */
    public function setReturnedByCapture(?bool $value): void {
        $this->getBackingStore()->set('returnedByCapture', $value);
    }

    /**
     * Sets the sendingSource property value. The Sending source opted out of
     * @param SendingSource|null $value Value to set for the sendingSource property.
    */
    public function setSendingSource(?SendingSource $value): void {
        $this->getBackingStore()->set('sendingSource', $value);
    }

    /**
     * Sets the via property value. How the person stopped; null on an opt-out recorded before the way was kept
     * @param OptOutVia|null $value Value to set for the via property.
    */
    public function setVia(?OptOutVia $value): void {
        $this->getBackingStore()->set('via', $value);
    }

}
