<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Serialization\AdditionalDataHolder;
use Microsoft\Kiota\Abstractions\Serialization\Parsable;
use Microsoft\Kiota\Abstractions\Serialization\ParseNode;
use Microsoft\Kiota\Abstractions\Serialization\SerializationWriter;
use Microsoft\Kiota\Abstractions\Store\BackedModel;
use Microsoft\Kiota\Abstractions\Store\BackingStore;
use Microsoft\Kiota\Abstractions\Store\BackingStoreFactorySingleton;
use Microsoft\Kiota\Abstractions\Types\TypeUtils;

/**
 * The Workspace's sending rules: its Frequency caps and its Sending windows. A new Workspace hasthree marketing texts per 1440 minutes on SMS and an SMS window of 8:00 to 20:00 every day. TheWorkspace answers for its compliance: the app keeps no table of laws, and the defaults are notlegal advice.
*/
class SendingRules implements AdditionalDataHolder, BackedModel, Parsable 
{
    /**
     * @var BackingStore $backingStore Stores model information.
    */
    private BackingStore $backingStore;
    
    /**
     * Instantiates a new SendingRules and sets the default values.
    */
    public function __construct() {
        $this->backingStore = BackingStoreFactorySingleton::getInstance()->createBackingStore();
        $this->setAdditionalData([]);
    }

    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param ParseNode $parseNode The parse node to use to read the discriminator value and create the object
     * @return SendingRules
    */
    public static function createFromDiscriminatorValue(ParseNode $parseNode): SendingRules {
        return new SendingRules();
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
            'frequencyCaps' => fn(ParseNode $n) => $o->setFrequencyCaps($n->getCollectionOfObjectValues([FrequencyCap::class, 'createFromDiscriminatorValue'])),
            'sendingWindows' => fn(ParseNode $n) => $o->setSendingWindows($n->getCollectionOfObjectValues([SendingWindow::class, 'createFromDiscriminatorValue'])),
        ];
    }

    /**
     * Gets the frequencyCaps property value. The Frequency caps
     * @return array<FrequencyCap>|null
    */
    public function getFrequencyCaps(): ?array {
        $val = $this->getBackingStore()->get('frequencyCaps');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, FrequencyCap::class);
            /** @var array<FrequencyCap>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'frequencyCaps'");
    }

    /**
     * Gets the sendingWindows property value. The Sending windows
     * @return array<SendingWindow>|null
    */
    public function getSendingWindows(): ?array {
        $val = $this->getBackingStore()->get('sendingWindows');
        if (is_array($val) || is_null($val)) {
            TypeUtils::validateCollectionValues($val, SendingWindow::class);
            /** @var array<SendingWindow>|null $val */
            return $val;
        }
        throw new \UnexpectedValueException("Invalid type found in backing store for 'sendingWindows'");
    }

    /**
     * Serializes information the current object
     * @param SerializationWriter $writer Serialization writer to use to serialize this model
    */
    public function serialize(SerializationWriter $writer): void {
        $writer->writeCollectionOfObjectValues('frequencyCaps', $this->getFrequencyCaps());
        $writer->writeCollectionOfObjectValues('sendingWindows', $this->getSendingWindows());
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
     * Sets the frequencyCaps property value. The Frequency caps
     * @param array<FrequencyCap>|null $value Value to set for the frequencyCaps property.
    */
    public function setFrequencyCaps(?array $value): void {
        $this->getBackingStore()->set('frequencyCaps', $value);
    }

    /**
     * Sets the sendingWindows property value. The Sending windows
     * @param array<SendingWindow>|null $value Value to set for the sendingWindows property.
    */
    public function setSendingWindows(?array $value): void {
        $this->getBackingStore()->set('sendingWindows', $value);
    }

}
